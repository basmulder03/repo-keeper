// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"strings"
	"testing"

	"github.com/basmulder03/repo-keeper/internal/store"
)

func TestHeldRepo_ShownAsManualOnly_NotAsADate(t *testing.T) {
	r := store.Repo{NextSync: store.Held, NeedsAttention: true, LastStatus: "failed", LastReason: "clone-timeout"}
	if got := until(r.NextSync); got != "manual only" {
		t.Fatalf("until=%q", got)
	}
	if got := stamp(r.NextSync); got != "on hold" {
		t.Fatalf("stamp=%q", got)
	}
	if got := statusOf(r); got[0] != "err" || !strings.Contains(got[1], "clone-timeout") {
		t.Fatalf("status=%v", got)
	}
}
