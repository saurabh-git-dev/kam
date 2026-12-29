package host

import "kam/internal/contracts/host"

// Hosts are the host services this kam offers providers, by the name a provider gives in About().Uses. Each is handed
// alone in its own struct, so that a provider cannot assert its way to a service it did not name.
func (s Service) Hosts() map[string]func(kind string) any {
	return map[string]func(kind string) any{
		host.UsesPeople:    func(kind string) any { return struct{ host.People }{hostCore{s, kind}} },
		host.UsesItems:     func(kind string) any { return struct{ host.Items }{hostCore{s, kind}} },
		host.UsesEdits:     func(kind string) any { return struct{ host.Edits }{hostCore{s, kind}} },
		host.UsesFiles:     func(kind string) any { return struct{ host.Files }{hostCore{s, kind}} },
		host.UsesReminders: func(kind string) any { return struct{ host.Reminders }{hostCore{s, kind}} },
		host.UsesBrand:     func(kind string) any { return struct{ host.Brand }{hostCore{s, kind}} },
	}
}
