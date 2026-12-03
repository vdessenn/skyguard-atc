// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Jean-Daniel Boutin, Victor Dessenne, Maksen Ghrous, Paul Wacquet

package object

import "github.com/vdessenn/skyguard-atc/backend/internal/model"

type Waypoint struct {
	ID          string           `json:"id"`
	Coordinates model.Coordinate `json:"coordinates"`
}
