package services

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
	shared "kam/internal/core/app/queries"
	"kam/internal/platform/product"

	"github.com/jackc/pgx/v5"
)

var (
	errOtherKey = errors.New("KAM_SECRET_KEY is not the key that this database goes with, so " + product.Name + " does not start: it could not read the keys and tokens saved in it. " +
		"Set KAM_SECRET_KEY to the key this " + product.Name + " had before. If that key is lost, run: " + product.Name + " secret-key accept. " +
		"It lists what has to be entered again, and takes the new key with --yes. See docs/deploy.md")
	errOpensNothing = errors.New("KAM_SECRET_KEY opens none of the keys and tokens saved in this database, so " + product.Name + " does not start. " +
		"Older versions kept the key in the file integration.key: set KAM_SECRET_KEY to its content as base64. If it is lost, run: " + product.Name + " secret-key accept. " +
		"It lists what has to be entered again, and takes the new key with --yes. See docs/deploy.md")
)

// CheckSecretKey stops a start with another key than the database goes with. The first start saves which key that is;
// a database from before that was saved has to have something that the key opens, or nothing sealed at all.
func (c *Core) CheckSecretKey(ctx context.Context) error {
	saved, err := c.Shared().SecretKeyFingerprint(ctx)
	if err != nil {
		return err
	}
	if saved == "" {
		opened, unreadable, err := c.CheckSealed(ctx)
		if err != nil {
			return err
		}
		if opened == 0 && len(unreadable) > 0 {
			return errOpensNothing
		}
		if err := c.Shared().ClaimSecretKey(ctx, c.IntegrationCipher.Fingerprint()); err != nil {
			return err
		}
		if saved, err = c.Shared().SecretKeyFingerprint(ctx); err != nil {
			return err
		}
	}
	if saved != c.IntegrationCipher.Fingerprint() {
		return errOtherKey
	}
	return nil
}

// AcceptSecretKey makes the database go with the key of this server, for when the earlier one is lost. What was sealed
// with that stays as it is, and Root is told to enter it again.
func (c *Core) AcceptSecretKey(ctx context.Context) error {
	err := c.Tx(ctx, func(tx pgx.Tx) error {
		q := c.Shared().WithTx(tx)
		if err := q.AcceptSecretKey(ctx, c.IntegrationCipher.Fingerprint()); err != nil {
			return err
		}
		return q.AddHistory(ctx, shared.AddHistoryParams{Actor: "Server command", Action: "Accepted another KAM_SECRET_KEY"})
	})
	if err != nil {
		return err
	}
	return c.Backups.TellUnreadable(ctx)
}

// CheckSealed opens every saved secret, says how many opened, and names what did not.
func (c *Core) CheckSealed(ctx context.Context) (opened int, unreadable []string, err error) {
	all, err := c.sealed(ctx)
	if err != nil {
		return 0, nil, err
	}
	for _, one := range all {
		if _, err := c.IntegrationCipher.Open(nil, nil, one.Value, one.Scope); err == nil {
			opened++
			continue
		}
		unreadable = append(unreadable, one.What)
	}
	slices.Sort(unreadable)
	return opened, slices.Compact(unreadable), nil
}

func (c *Core) sealed(ctx context.Context) ([]provider.Sealed, error) {
	var all []provider.Sealed
	for _, area := range []func(context.Context) ([]provider.Sealed, error){
		c.Accounts.Sealed, c.Backups.Sealed, c.CodeHosts.Sealed, c.Notifications.Sealed, c.Pilot.Sealed, c.Webhooks.Sealed,
	} {
		sealed, err := area(ctx)
		if err != nil {
			return nil, err
		}
		all = append(all, sealed...)
	}
	plugs := map[string]func(kind string) *provider.Plug{chat.Families.Name: c.Chat.Plug, codehost.Families.Name: c.CodeHosts.Plug}
	for _, one := range provider.Registered() {
		sealer, ok := one.(provider.Sealer)
		if !ok {
			continue
		}
		sealed, err := sealer.Sealed(ctx, plugs[one.About().Point](one.Kind()))
		if err != nil {
			return nil, fmt.Errorf("saved secrets of %s: %w", one.Kind(), err)
		}
		all = append(all, sealed...)
	}
	return all, nil
}
