// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Jean-Daniel Boutin, Victor Dessenne, Maksen Ghrous, Paul Wacquet

package handler

import (
	"encoding/json"
	"github.com/vdessenn/skyguard-atc/backend/internal/engine"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type SettingsHandler struct {
	sim *engine.Simulation
}

func NewSettingsHandler(s *engine.Simulation) *SettingsHandler {
	return &SettingsHandler{sim: s}
}

func (h *SettingsHandler) SetSpeedFactor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Unable to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	valueStr := strings.TrimSpace(string(body))

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		http.Error(w, "Body must be a float64", http.StatusBadRequest)
		return
	}

	// FIXME: aucune validation (NaN, <=0, énorme), écriture sans verrou (course avec step()), toute méthode HTTP acceptée. (ROADMAP P0)
	// TODO(v2): http.MaxBytesReader, POST uniquement, CORS/auth si exposé hors localhost.
	h.sim.SpeedFactor = value
	log.Printf("Changement de vitesse d'exécution : %s", body)

	json.NewEncoder(w).Encode("OK")
}
