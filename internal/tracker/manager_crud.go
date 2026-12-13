package tracker

import (
	"fmt"
	"strings"
	"time"
)

// Add creates a tracker (idempotent on URL) and returns it.
func (m *manager) Add(rawURL, label string) (Tracker, error) {
	rawURL = strings.TrimSpace(rawURL)
	if !ValidTrackerURL(rawURL) {
		return Tracker{}, ErrUnsupportedScheme
	}

	db, err := m.gorm()
	if err != nil {
		return Tracker{}, err
	}

	now := time.Now()
	scheme := string(ParseScheme(rawURL))

	if err := db.Exec(`
insert into trackers (url, scheme, status, origin, label, created_at, updated_at)
values (?, ?, 'enabled', 'custom', nullif(?, ''), ?, ?)
on conflict (url) do update set label = coalesce(nullif(?, ''), trackers.label), updated_at = excluded.updated_at`,
		rawURL, scheme, label, now, now, label).Error; err != nil {
		return Tracker{}, err
	}

	return m.byURL(rawURL)
}

func (m *manager) byURL(rawURL string) (Tracker, error) {
	list, err := m.List()
	if err != nil {
		return Tracker{}, err
	}

	for _, t := range list {
		if t.URL == rawURL {
			return t, nil
		}
	}

	return Tracker{}, ErrTrackerNotFound
}

// Import adds many tracker URLs, reporting how many were added/skipped.
func (m *manager) Import(urls []string, origin string) (int, int, error) {
	added := 0
	skipped := 0

	for _, raw := range urls {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}

		if !ValidTrackerURL(raw) {
			skipped++

			continue
		}

		if _, err := m.addWithOrigin(raw, origin); err != nil {
			skipped++

			continue
		}

		added++
	}

	return added, skipped, nil
}

func (m *manager) addWithOrigin(rawURL, origin string) (Tracker, error) {
	db, err := m.gorm()
	if err != nil {
		return Tracker{}, err
	}

	now := time.Now()
	scheme := string(ParseScheme(rawURL))
	if origin == "" {
		origin = "imported"
	}

	if err := db.Exec(`
insert into trackers (url, scheme, status, origin, created_at, updated_at)
values (?, ?, 'enabled', ?, ?, ?)
on conflict (url) do nothing`, rawURL, scheme, origin, now, now).Error; err != nil {
		return Tracker{}, err
	}

	return m.byURL(rawURL)
}

// Update changes the label and/or status of a tracker.
func (m *manager) Update(id int64, label, status *string) (Tracker, error) {
	db, err := m.gorm()
	if err != nil {
		return Tracker{}, err
	}

	updates := map[string]any{"updated_at": time.Now()}

	if label != nil {
		updates["label"] = *label
	}

	if status != nil {
		if *status != "enabled" && *status != "disabled" {
			return Tracker{}, fmt.Errorf("invalid status %q", *status)
		}

		updates["status"] = *status
	}

	res := db.Table("trackers").Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return Tracker{}, res.Error
	}

	if res.RowsAffected == 0 {
		return Tracker{}, ErrTrackerNotFound
	}

	list, err := m.List()
	if err != nil {
		return Tracker{}, err
	}

	for _, t := range list {
		if t.ID == id {
			return t, nil
		}
	}

	return Tracker{}, ErrTrackerNotFound
}

// Delete removes a tracker by id.
func (m *manager) Delete(id int64) error {
	db, err := m.gorm()
	if err != nil {
		return err
	}

	return db.Exec("delete from trackers where id = ?", id).Error
}
