// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Jean-Daniel Boutin, Victor Dessenne, Maksen Ghrous, Paul Wacquet

package agent

import (
	"context"
	"testing"
)

// Régression : avec la régulation de vitesse active, Decide doit quand même
// vider la boîte aux lettres (sinon Neighbors reste vide et les directives sont ignorées).
func TestDecideDrainsInboxWhenSpeedRegEnabled(t *testing.T) {
	a := NewAircraft("AFR1", "COMMERCIAL")
	a.SpeedRegEnabled = true
	inbox := make(chan Message, 1)
	a.Start(Mailbox{Inbox: inbox}, nil)

	inbox <- Message{Type: MessageTypeADSB, ADSB: &ADSBReport{Emitter: "AFR2"}}
	a.Decide(context.Background())

	a.Mu.RLock()
	defer a.Mu.RUnlock()
	if _, ok := a.Neighbors["AFR2"]; !ok {
		t.Fatal("ADS-B report not consumed while SpeedRegEnabled")
	}
}
