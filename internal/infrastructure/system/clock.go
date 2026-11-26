package system

import (
	"time"

	"github.com/Alp4g4/alp-etit/internal/application/ports/clock"
)

type Clock struct{}

func NewClock() Clock { return Clock{} }

func (Clock) Now() time.Time { return time.Now().UTC() }

var _ clock.Clock = Clock{}
