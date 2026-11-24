package service

import "passwallswitch/internal/pkg/go-openwrt/uci"

func toEntries(sections []uci.Section) ([]Entry, bool) {
	if len(sections) == 0 {
		return nil, false
	}

	entries := make([]Entry, 0, len(sections))

	for _, section := range sections {
		entry, ok := toEntry(section)
		if !ok {
			continue
		}

		entries = append(entries, entry)
	}

	if len(entries) == 0 {
		return nil, false
	}

	return entries, true
}

func toEntry(section uci.Section) (Entry, bool) {
	return Entry{data: section}, true
}
