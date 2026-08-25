package collector

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/fmotalleb/go-tools/log"

	"github.com/fmotalleb/north_outage/config"
	"github.com/fmotalleb/north_outage/database"
	"github.com/fmotalleb/north_outage/models"
)

// CollectAndStore runs the collector, deduplicates results, persists new
// events, removes future events dropped by upstream (returning them so
// listeners can be notified), and runs garbage collection on expired events.
func CollectAndStore(ctx context.Context, cfg *config.Config) ([]models.Event, []models.Event, error) {
	ctx, logger := log.AsNamedChild(ctx, "CollectorCycle")
	ctx, cancel := context.WithTimeout(ctx, cfg.CollectTimeout)
	defer cancel()

	db := database.Get()
	logger.Info("starting data collection")

	events, err := Collect(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("collector failed: %w", err)
	}

	// Deduplicate against database hashes.
	existingHashes := make(map[string]struct{})
	var storedHashes []string
	db.Table("events").Select("hash").Find(&storedHashes)
	for _, h := range storedHashes {
		existingHashes[h] = struct{}{}
	}
	newEvents := make([]models.Event, 0)
	err = db.Transaction(func(tx *gorm.DB) error {
		for _, ev := range events {
			if _, exists := existingHashes[ev.Hash]; exists {
				continue
			}
			if err = tx.Create(&ev).Error; err != nil {
				return err
			}
			newEvents = append(newEvents, ev)
			existingHashes[ev.Hash] = struct{}{}
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to persist events: %w", err)
	}

	// Only treat future events missing from the response as removed when the
	// collection actually returned some data; an empty/failed scrape should
	// never wipe the schedule.
	removedEvents := make([]models.Event, 0)
	if len(events) > 0 {
		collectedHashes := make(map[string]struct{}, len(events))
		for _, ev := range events {
			collectedHashes[ev.Hash] = struct{}{}
		}
		removedEvents, err = RemoveStaleFutureEvents(db, collectedHashes)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to remove stale future events: %w", err)
		}
		if len(removedEvents) > 0 {
			logger.Info("removed stale future events", zap.Int("items", len(removedEvents)))
		}
	}

	if gcErr := RunEventsGC(cfg.RotateAfter, db); gcErr != nil {
		logger.Warn("event garbage collection failed", zap.Error(gcErr))
	}
	return newEvents, removedEvents, nil
}

// RemoveStaleFutureEvents deletes future events whose hash is absent from
// the given set of freshly collected hashes (meaning upstream removed or
// rescheduled them). Their scheduled notifications are deleted too, and the
// removed events are returned so listeners can be notified of the removal.
func RemoveStaleFutureEvents(db *gorm.DB, collectedHashes map[string]struct{}) ([]models.Event, error) {
	var stale []models.Event
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where(`"start_at" > ?`, time.Now().UTC()).Find(&stale).Error; err != nil {
			return err
		}
		removed := make([]models.Event, 0, len(stale))
		for _, ev := range stale {
			if _, exists := collectedHashes[ev.Hash]; exists {
				continue
			}
			removed = append(removed, ev)
		}
		stale = removed
		if len(stale) == 0 {
			return nil
		}
		ids := make([]uint, len(stale))
		for i, ev := range stale {
			ids[i] = ev.ID
		}
		// ScheduledNotification has no cascade constraint on Event, clean it up explicitly.
		if err := tx.Where("event_id IN ?", ids).Delete(&models.ScheduledNotification{}).Error; err != nil {
			return err
		}
		return tx.Unscoped().Where("id IN ?", ids).Delete(&models.Event{}).Error
	})
	if err != nil {
		return nil, err
	}
	return stale, nil
}

// RunEventsGC removes expired events from the database where end_at is
// older than the given maxAge.
func RunEventsGC(maxAge time.Duration, db *gorm.DB) error {
	cutoff := time.Now().UTC().Add(-maxAge)

	return db.
		Where(`"end_at" <= ?`, cutoff).
		Unscoped().
		Delete(&models.Event{}).
		Error
}
