package reminders

import (
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

func (s Handlers) Routes(scoped *spec.Group) {
	own := scoped.Group("/reminders")
	own.GET("", middleware.Need("reminders.read"), s.ListReminders).Query(ListQuery{}).Returns(200, base.Page[Reminder]{})
	own.POST("", middleware.Need("reminders.write"), s.AddReminder).Reads(ReminderInput{}).Returns(201, Reminder{}).Problems(400, 422)
	own.GET("/channels", middleware.Need("reminders.read"), s.ReminderChannels).Returns(200, base.Page[Channel]{})
	own.POST("/runs/:run/snooze", middleware.Need("reminders.write"), s.SnoozeRun).Reads(SnoozeInput{}).Returns(200, Snoozed{}).Problems(400, 404, 422)
	own.POST("/preview", middleware.Need("reminders.read"), s.PreviewReminder).Reads(PreviewInput{}).Returns(200, Preview{}).Problems(400, 422)
	own.GET("/:reminder", middleware.Need("reminders.read"), s.ShowReminder).Returns(200, Reminder{}).Problems(404)
	own.POST("/:reminder", middleware.Need("reminders.write"), s.ChangeReminder).Reads(ReminderChange{}).Returns(200, Reminder{}).Problems(400, 404, 422)
	own.POST("/:reminder/remove", middleware.Need("reminders.write"), s.RemoveReminder).Returns(200, Reminder{}).Problems(404)
	own.POST("/:reminder/restore", middleware.Need("reminders.write"), s.RestoreReminder).Returns(200, Reminder{}).Problems(404, 422)
	own.POST("/:reminder/run", middleware.Need("reminders.write"), s.RunReminder).Returns(200, Reminder{}).Problems(404, 422)
	own.GET("/:reminder/runs", middleware.Need("reminders.read"), s.ReminderRuns).Query(RunsQuery{}).Returns(200, base.Page[Run]{}).Problems(400, 404)
}
