package events

import (
	"goravel/app/models"

	"github.com/goravel/framework/contracts/event"
)

type StudentAbsence struct {
	Student     *models.Student
	SessionName string
}

func (receiver *StudentAbsence) Handle(args []event.Arg) ([]event.Arg, error) {
	return args, nil
}
