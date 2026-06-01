package motionsensor

import (
	"fmt"
	"time"

	"example.com/internal/models"
)

type Client struct {
	pin        int
	sensorName string
	debounce   int
}

func New(pin int, sensorName string, debounceDuration int) *Client {
	return &Client{
		pin,
		sensorName,
		debounceDuration,
	}
}

func (c *Client) ListenToTrigger() <-chan models.MotionEvent {
	eventChan := make(chan models.MotionEvent)
	go func() {
		defer close(eventChan)
		ticker := time.NewTicker(time.Duration(c.debounce) * time.Millisecond)
		defer ticker.Stop()
		var tickCount int

		for {
			select {
			case <-ticker.C:
				if !c.readPin() {
					continue
				}
				tickCount++
				event := models.MotionEvent{
					ID:         fmt.Sprintf("EVT-%d", tickCount),
					TimeStamp:  time.Now(),
					SensorName: c.sensorName,
				}
				select {
				case eventChan <- event:
				default:
					// drop event if nobody is reading — avoid blocking the poll loop
				}
			}
		}
	}()
	return eventChan
}

// readPin checks the hardware pin state.
// Stub — returns false until wired to a real GPIO driver.
func (c *Client) readPin() bool {
	return false
}
