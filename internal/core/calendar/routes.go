package calendar

import "kam/internal/core/spec"

// Routes are the calendar link of the person who is signed in.
func (s Handlers) Routes(private *spec.Group) {
	// The web app's client has these under auth, as before they had a folder of their own.
	private = private.In("auth")
	private.GET("/calendar-link", s.CalendarLink).Returns(200, CalendarLinkAnswer{})
	private.POST("/calendar-link", s.NewCalendarLink).Returns(200, NewCalendarLinkAnswer{})
	private.POST("/calendar-link/remove", s.RemoveCalendarLink).Returns(204, nil)
}

// PublicRoutes are the calendar feed itself, which a calendar program reads with the token in its address.
func (s Handlers) PublicRoutes(router *spec.Group) {
	router.In("auth").GET(CalendarPath+":token", s.Calendar).Raw(200, "text/calendar").Problems(404)
}
