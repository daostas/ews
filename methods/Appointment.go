package methods

import (
	"fmt"
	"github.com/daostas/ews/types"
)

type Appointment struct {
	s                *Server
	ItemId           types.ItemId
	Subject          string
	Start            string
	End              string
	Location         string
	Body             string
	RequiredAttendee []string
	OptionalAttendee []string
	Details          types.CalendarItem
}

func (s Server) NewAppointment(app Appointment) *Appointment {
	app.s = &s
	return &app
}

func (app *Appointment) Bind(id string) error {

	res, err := app.s.GetItem(id)
	if err != nil {
		return err
	}

	item := res.GetItemResponse.ResponseMessages.GetItemResponseMessage.Items.CalendarItem
	app.ItemId = item.ItemId
	app.Subject = item.Subject
	app.Start = item.Start
	app.End = item.End
	app.Location = item.Location
	app.Body = item.Body.Content
	app.RequiredAttendee = nil
	app.OptionalAttendee = nil
	app.Details = item

	for _, v := range item.RequiredAttendees {
		if app.RequiredAttendee == nil {
			app.RequiredAttendee = []string{}
		}

		app.RequiredAttendee = append(app.RequiredAttendee, v.Mailbox.EmailAddress)
	}

	for _, v := range item.OptionalAttendees {
		if app.OptionalAttendee == nil {
			app.OptionalAttendee = []string{}
		}

		app.OptionalAttendee = append(app.OptionalAttendee, v.Mailbox.EmailAddress)
	}

	return nil
}

func (app *Appointment) syncChangeKey() error {
	if app.ItemId.Id == "" {
		return fmt.Errorf("ItemId is empty")
	}

	res, err := app.s.GetItem(app.ItemId.Id)
	if err != nil {
		return err
	}

	item := res.GetItemResponse.ResponseMessages.GetItemResponseMessage.Items.CalendarItem
	app.ItemId = item.ItemId

	return nil
}

func (app *Appointment) Load() error {
	if app.ItemId.Id == "" {
		return fmt.Errorf("ItemId is empty")
	}
	return app.Bind(app.ItemId.Id)
}

func (app *Appointment) Create() error {

	res, err := app.s.CreateCalendarItem(app.Subject, app.Start, app.End, app.Location, app.Body, app.RequiredAttendee, app.OptionalAttendee)
	if err != nil {
		return err
	}

	item := res.CreateItemResponse.ResponseMessages.CreateItemResponseMessage.Items.CalendarItem
	app.ItemId = item.ItemId
	app.Details = item

	return nil
}

func (app *Appointment) Update(conflictResolution ConflictResolution, syncChangeKey ...bool) error {
	if len(syncChangeKey) != 0 {
		if syncChangeKey[0] {
			err := app.syncChangeKey()
			if err != nil {
				return err
			}
		}
	}

	res, err := app.s.UpdateItem(app.ItemId.Id, app.ItemId.ChangeKey, conflictResolution, app.Subject, app.Start, app.End, app.Location, app.Body, app.RequiredAttendee, app.OptionalAttendee)
	if err != nil {
		return err
	}

	item := res.UpdateItemResponse.ResponseMessages.UpdateItemResponseMessage.Items.CalendarItem
	app.ItemId = item.ItemId
	app.Details = item

	return nil
}

// Delete Удаляет встречу с ItemId.Id. Чтобы удаление было успешным, changeKey должен быть последней версии, как на почте.
// Иначе возникнет ошибка
// при syncChangeKey = true автоматически подтянет последний changeKey
func (app *Appointment) Delete(deleteType DeleteType, syncChangeKey ...bool) error {
	if len(syncChangeKey) != 0 {
		if syncChangeKey[0] {
			err := app.Load()
			if err != nil {
				return err
			}
		}
	}
	_, err := app.s.DeleteItem(app.ItemId.Id, app.ItemId.ChangeKey, deleteType)
	return err
}
