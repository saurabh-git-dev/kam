package app

import (
	"context"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
)

// Plugged is the background work of the providers, after the schedule: a provider adds its own with provider.Scheduled.
func Plugged() []Entry {
	var all []Entry
	for _, p := range provider.Registered() {
		scheduled, ok := p.(provider.Scheduled)
		if !ok {
			continue
		}
		for i, job := range scheduled.Jobs(&provider.Plug{Kind: p.Kind()}) {
			all = append(all, Entry{Name: job.Name, First: job.First, Every: job.Every, Round: func(s Jobs) func(context.Context) {
				return scheduled.Jobs(s.plug(p))[i].Round
			}})
		}
	}
	return all
}

// plug is what this kam hands a provider's jobs: the Plug of its point's service, with the core that the point asks
// for, and where its work reports how it went.
func (s Jobs) plug(p provider.Provider) *provider.Plug {
	plug := map[string]func(kind string) *provider.Plug{chat.Families.Name: s.Chat.Plug, codehost.Families.Name: s.CodeHosts.Plug}[p.About().Point](p.Kind())
	plug.Worked = func(ctx context.Context, work, doing string, err error) { s.note(ctx, work, failed(doing, err)) }
	return plug
}
