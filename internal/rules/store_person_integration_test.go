//go:build integration

package rules_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/nourtalaat/sidekick/internal/action"
	"github.com/nourtalaat/sidekick/internal/audit"
	"github.com/nourtalaat/sidekick/internal/config"
	"github.com/nourtalaat/sidekick/internal/rules"
)

func TestOnlyAPersonTurnsOnReadWrite(t *testing.T) {
	t.Parallel()

	readOnly := modeRoute("notes", action.ReadOnly, nil)
	approved := modeRoute("notes", action.Approved, nil)
	readWrite := modeRoute("notes", action.ReadWrite, nil)
	higher := func(r *config.Route) { r.Priority = 7 }
	untrusted := func(r *config.Route) { r.AllowUntrustedWrite = true }

	create := func(r config.Route) routeChange {
		return func(ctx context.Context, s *rules.Store, by rules.Actor) error {
			if _, err := s.CreateRoute(ctx, by, r); err != nil {
				return fmt.Errorf("create the route: %w", err)
			}

			return nil
		}
	}

	replace := func(version int, r config.Route, enabled bool) routeChange {
		return func(ctx context.Context, s *rules.Store, by rules.Actor) error {
			if _, err := s.ReplaceRoute(ctx, by, version, r, enabled); err != nil {
				return fmt.Errorf("replace the route: %w", err)
			}

			return nil
		}
	}

	set := func(change func(r *rules.Route)) routeChange {
		return func(ctx context.Context, s *rules.Store, by rules.Actor) error {
			_, err := s.SetRoute(ctx, by, "notes", func(r *rules.Route) error {
				change(r)

				return nil
			})
			if err != nil {
				return fmt.Errorf("set a field of the route: %w", err)
			}

			return nil
		}
	}

	remove := func(ctx context.Context, s *rules.Store, by rules.Actor) error {
		if _, err := s.DeleteRoute(ctx, by, "notes"); err != nil {
			return fmt.Errorf("delete the route: %w", err)
		}

		return nil
	}

	tests := []struct {
		name string
		// stored is the route a person saved before the change, if any.
		stored *config.Route
		// disabled turns the stored route off before the change.
		disabled bool
		change   routeChange
		// wantPersonErr and wantOtherErr are the errors for a person and
		// for any other actor.
		wantPersonErr, wantOtherErr error
		// wantNoAudit is set for a change that writes nothing for anyone.
		wantNoAudit bool
	}{
		{name: "create a read-only route", change: create(readOnly)},
		{name: "create an approved route", change: create(approved)},
		{name: "create a read-write route", change: create(readWrite), wantOtherErr: rules.ErrNeedsPerson},
		{
			name: "create an approved route with allowUntrustedWrite", change: create(modeRoute("notes", action.Approved, untrusted)),
			wantOtherErr: rules.ErrNeedsPerson,
		},
		{name: "change a read-only route to approved", stored: &readOnly, change: replace(1, approved, true)},
		{name: "edit an approved route", stored: &approved, change: replace(1, modeRoute("notes", action.Approved, higher), true)},
		{name: "change an approved route to read-write", stored: &approved, change: replace(1, readWrite, true), wantOtherErr: rules.ErrNeedsPerson},
		{
			name: "set allowUntrustedWrite on an approved route", stored: &approved,
			change: replace(1, modeRoute("notes", action.Approved, untrusted), true), wantOtherErr: rules.ErrNeedsPerson,
		},
		{
			name: "keep allowUntrustedWrite in an edit of an approved route", stored: new(modeRoute("notes", action.Approved, untrusted)),
			change: replace(1, modeRoute("notes", action.Approved, func(r *config.Route) { higher(r); untrusted(r) }), true), wantOtherErr: rules.ErrNeedsPerson,
		},
		{
			name: "remove allowUntrustedWrite from an approved route", stored: new(modeRoute("notes", action.Approved, untrusted)),
			change: replace(1, approved, true),
		},
		{
			name: "edit a read-write route", stored: &readWrite,
			change: replace(1, modeRoute("notes", action.ReadWrite, higher), true), wantOtherErr: rules.ErrNeedsPerson,
		},
		{name: "change a read-write route to approved", stored: &readWrite, change: replace(1, approved, true), wantOtherErr: rules.ErrNeedsPerson},
		{name: "turn a read-write route off", stored: &readWrite, change: replace(1, readWrite, false), wantOtherErr: rules.ErrNeedsPerson},
		{name: "turn a read-write route on", stored: &readWrite, disabled: true, change: replace(2, readWrite, true), wantOtherErr: rules.ErrNeedsPerson},
		{name: "save a read-write route as it is", stored: &readWrite, change: replace(1, readWrite, true), wantNoAudit: true},
		{
			name: "edit an old version of a read-write route", stored: &readWrite, change: replace(9, approved, true),
			wantPersonErr: rules.ErrStale, wantOtherErr: rules.ErrStale,
		},
		{
			name: "set one field of a read-write route", stored: &readWrite,
			change: set(func(r *rules.Route) { r.Config.Priority = 7 }), wantOtherErr: rules.ErrNeedsPerson,
		},
		{
			name: "a read-write route that fails the config checks", stored: &approved,
			change:        replace(1, modeRoute("notes", action.ReadWrite, func(r *config.Route) { r.Actions = nil }), true),
			wantPersonErr: config.Errors{}, wantOtherErr: rules.ErrNeedsPerson,
		},
		{name: "delete a read-write route", stored: &readWrite, change: remove},
	}

	actors := []struct {
		name   string
		by     rules.Actor
		person bool
	}{
		{name: "a person", by: actor, person: true},
		{name: "a token", by: rules.Actor{Kind: audit.ActorToken, ID: uuid.NewString()}},
		{name: "an actor of no known kind", by: rules.Actor{ID: uuid.NewString()}},
	}

	for _, tt := range tests {
		for _, who := range actors {
			if who.by.Kind == "" && tt.wantOtherErr == nil {
				continue
			}

			t.Run(tt.name+" by "+who.name, func(t *testing.T) {
				t.Parallel()

				pool, _ := setup(t)
				store := rules.NewStore(pool, readWriteConfig())

				if tt.stored != nil {
					_, err := store.CreateRoute(t.Context(), actor, *tt.stored)
					require.NoError(t, err)
				}

				if tt.disabled {
					_, err := store.ReplaceRoute(t.Context(), actor, 1, *tt.stored, false)
					require.NoError(t, err)
				}

				before, err := store.Load(t.Context())
				require.NoError(t, err)

				audited := len(auditRows(t, pool))

				want := tt.wantOtherErr
				if who.person {
					want = tt.wantPersonErr
				}

				requireErr(t, tt.change(t.Context(), store, who.by), want)

				after, err := store.Load(t.Context())
				require.NoError(t, err)

				if want != nil || tt.wantNoAudit {
					require.Equal(t, before, after, "nothing is stored")
					require.Len(t, auditRows(t, pool), audited, "nothing is audited")

					return
				}

				require.NotEqual(t, before, after)
				require.Len(t, auditRows(t, pool), audited+1)
			})
		}
	}
}

// routeChange is a change of the route notes that by asks for.
type routeChange func(ctx context.Context, s *rules.Store, by rules.Actor) error

// modeRoute is a runtime route in mode that takes the alerts of a trusted
// intake, and lists an action unless it is read-only.
func modeRoute(name string, mode action.Mode, change func(r *config.Route)) config.Route {
	return runtimeRoute(name, 10, func(r *config.Route) {
		r.Mode = mode
		r.Match = &config.Match{Intake: []string{"alertmanager"}}

		if mode != action.ReadOnly {
			r.Actions = []string{"monitor-note"}
		}

		if change != nil {
			change(r)
		}
	}).Config
}

// readWriteConfig is fileConfig with an action and a trusted intake, which
// a read-write route needs.
func readWriteConfig() *config.Config {
	cfg := fileConfig()
	cfg.Actions.Definitions = map[string]config.Section{"monitor-note": {Type: "note.create"}}
	cfg.Intake.Webhooks = map[string]config.Webhook{"alertmanager": {Trusted: true}}

	return cfg
}
