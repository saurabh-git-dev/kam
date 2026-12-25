package reminders

import (
	"kam/internal/core/base"
	"kam/internal/core/spec"
)

func (s Handlers) Routes(scoped *spec.Group) {
	own := scoped.Group("/reminders")
	own.GET("", s.ListReminders).Query(ListQuery{}).Returns(200, base.Page[Reminder]{})
	own.POST("", s.AddReminder).Reads(ReminderInput{}).Returns(201, Reminder{}).Problems(400, 422)
	own.GET("/channels", s.ReminderChannels).Returns(200, base.Page[Channel]{})
	own.POST("/runs/:run/snooze", s.SnoozeRun).Reads(SnoozeInput{}).Returns(200, Snoozed{}).Problems(400, 404, 422)
	own.POST("/preview", s.PreviewReminder).Reads(PreviewInput{}).Returns(200, Preview{}).Problems(400, 422)
	own.GET("/:reminder", s.ShowReminder).Returns(200, Reminder{}).Problems(404)
	own.POST("/:reminder", s.ChangeReminder).Reads(ReminderChange{}).Returns(200, Reminder{}).Problems(400, 404, 422)
	own.POST("/:reminder/remove", s.RemoveReminder).Returns(200, Reminder{}).Problems(404)
	own.POST("/:reminder/restore", s.RestoreReminder).Returns(200, Reminder{}).Problems(404, 422)
	own.POST("/:reminder/run", s.RunReminder).Returns(200, Reminder{}).Problems(404, 422)
	own.GET("/:reminder/runs", s.ReminderRuns).Query(RunsQuery{}).Returns(200, base.Page[Run]{}).Problems(400, 404)
}
