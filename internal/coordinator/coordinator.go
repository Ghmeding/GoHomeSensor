package coordinator

import "example.com/internal/models"

// motionSensor detects motion and emits events.
type motionSensor interface {
	ListenToTrigger() <-chan models.MotionEvent
}

// camera captures a snapshot in response to a motion event.
type camera interface {
	Capture(event models.MotionEvent) (models.SnapShot, error)
	Health() error
}

// Coordinator orchestrates the motion-detection pipeline.
type Coordinator struct {
	sensor motionSensor
	cam    camera
}

// New creates a Coordinator with the given dependencies.
func New(sensor motionSensor, cam camera) *Coordinator {
	return &Coordinator{sensor: sensor, cam: cam}
}
