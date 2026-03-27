// Package startup provides consistent boot-time logging helpers for RPDS services.
package startup

import (
	"fmt"
	"log"
	"time"
)

// Phase logs a startup phase with a concise detail string.
func Phase(service, phase, detail string) {
	if detail == "" {
		log.Printf("[%s] %s", service, phase)
		return
	}
	log.Printf("[%s] %s: %s", service, phase, detail)
}

// Ready logs that a service is fully configured and ready to accept traffic.
func Ready(service, addr string) {
	log.Printf("[%s] ready: listening on %s", service, addr)
}

// PhaseTimer tracks elapsed time for a startup phase.
type PhaseTimer struct {
	service string
	phase   string
	detail  string
	start   time.Time
}

// Begin starts a timed startup phase and logs its first message immediately.
func Begin(service, phase, detail string) PhaseTimer {
	Phase(service, phase, detail)
	return PhaseTimer{
		service: service,
		phase:   phase,
		detail:  detail,
		start:   time.Now(),
	}
}

// Done logs completion of the timed phase including elapsed time.
func (timer PhaseTimer) Done(detail string) {
	elapsed := time.Since(timer.start).Round(time.Millisecond)
	message := detail
	if message == "" {
		message = timer.detail
	}
	if message == "" {
		message = fmt.Sprintf("completed in %s", elapsed)
	} else {
		message = fmt.Sprintf("%s in %s", message, elapsed)
	}
	Phase(timer.service, timer.phase, message)
}
