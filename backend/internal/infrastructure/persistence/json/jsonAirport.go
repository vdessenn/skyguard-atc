// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Jean-Daniel Boutin, Victor Dessenne, Maksen Ghrous, Paul Wacquet

package json

// AerodromeHeliport (Ahp)

type Ahp struct {
	AhpUid           AhpUid  `json:"ahpUid"`
	OrgUid           string  `json:"orgUid"`
	GeoLat           float64 `json:"geoLat"`
	GeoLong          float64 `json:"geoLong"`
	CodeDatum        string  `json:"codeDatum"`
	ValTransitionAlt int     `json:"valTransitionAlt"`
	UomTransitionAlt string  `json:"uomTransitionAlt"`
}

type AhpUid struct {
	Mid    int    `json:"mid"`
	CodeId string `json:"codeId"`
}
