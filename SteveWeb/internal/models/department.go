package models

import "time"

type Department struct {
	ID        int
	Name      string
	CreatedAt time.Time
}
