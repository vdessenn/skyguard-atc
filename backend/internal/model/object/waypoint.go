package object

import "github.com/vdessenn/skyguard-atc/backend/internal/model"

type Waypoint struct {
	ID          string           `json:"id"`
	Coordinates model.Coordinate `json:"coordinates"`
}
