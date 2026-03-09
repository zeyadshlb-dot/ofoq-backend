package providers

import (
	"goravel/app/database"
	"goravel/app/events"
	"goravel/app/facades"
	"goravel/app/listeners"

	"github.com/goravel/framework/contracts/event"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/contracts/schedule"
)

type AppServiceProvider struct {
}

func (receiver *AppServiceProvider) Register(app foundation.Application) {
}

func (receiver *AppServiceProvider) Boot(app foundation.Application) {
	// Initialize MongoDB connection on startup after configuration is loaded.
	database.InitMongoDB()

	// Register Events and Listeners
	facades.Event().Register(map[event.Event][]event.Listener{
		&events.StudentAbsence{}: {
			&listeners.SendAutomationMessage{},
		},
	})

	// Register the scheduled task
	facades.Schedule().Register([]schedule.Event{
		facades.Schedule().Command("app:daily-whatsapp-brief").DailyAt("00:00"),
		facades.Schedule().Command("app:process-whatsapp-queue").EveryMinute(),
	})
}
