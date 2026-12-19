package pilot

import (
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/core/spec"
)

// Routes are Pilot, its chats and the settings of AI.
func (s Handlers) Routes(scoped *spec.Group) {
	scoped.GET("/ai", s.AIStatus).Returns(200, AIStatusAnswer{})
	scoped.GET("/ai/people", middleware.Need("ai.use"), s.People).Returns(200, base.Page[queries.AIPeopleRow]{})
	scoped.GET("/ai/chats", s.ListChats).Query(ListChatsQuery{}).Returns(200, base.Page[queries.AIChatsRow]{}).Problems(400)
	scoped.POST("/ai/chats", middleware.Need("ai.use"), s.NewChat).Reads(NewChatInput{}).Returns(201, NewChatAnswer{}).Problems(400, 404, 409)
	scoped.GET("/ai/chats/:chat", s.ShowChat).Returns(200, ShowChatAnswer{}).Problems(404)
	scoped.POST("/ai/chats/:chat", s.ChangeChat).Reads(ChangeChatInput{}).Returns(204, nil).Problems(400, 404)
	scoped.POST("/ai/chats/:chat/remove", s.RemoveChat).Returns(204, nil).Problems(404)
	scoped.POST("/ai/chats/:chat/stop", s.StopResearch).Returns(204, nil).Problems(404)
	scoped.GET("/ai/repositories", middleware.Need("ai.use"), s.Repositories).Query(RepositoriesQuery{}).Returns(200, RepositoriesAnswer{}).Problems(409, 502)
	scoped.POST("/ai/chats/:chat/messages", middleware.Need("ai.use"), s.AskChat).Reads(AskChatInput{}).Streams(200, "application/x-ndjson", ChatQuiet{}, ChatText{}, ChatStep{}, ChatEnd{}).Problems(400, 404, 409, 422, 429, 502)
	scoped.POST("/ai/chats/:chat/files", middleware.Need("ai.use"), s.AddChatFile).ReadsRaw("application/octet-stream").Query(AddChatFileQuery{}).Returns(201, base.Uploaded{}).Problems(400, 404, 413, 503)
	scoped.GET("/ai/chats/:chat/files/:file", s.ChatFile).Query(base.FileQuery{}).Raw(200, "application/octet-stream").Raw(206, "application/octet-stream").Problems(404, 410, 502, 503)
	scoped.POST("/ai/chats/:chat/messages/:message/rating", s.RateAnswer).Reads(RateAnswerInput{}).Returns(204, nil).Problems(400, 404)
	scoped.GET("/ai/chats/:chat/suggestions", s.ListSuggestions).Returns(200, base.Page[ShownSuggestion]{}).Problems(404, 409)
	scoped.POST("/ai/chats/:chat/suggestions", s.DecideSuggestions).Reads(DecideSuggestionsInput{}).Returns(200, DecideSuggestionsAnswer{}).Problems(400, 404, 409)
	scoped.POST("/ai/chats/:chat/suggestions/:suggestion", s.EditSuggestion).Reads(EditSuggestionInput{}).Returns(204, nil).Problems(400, 404, 409)
	ai := scoped.Group("/integrations/ai", middleware.Need("ai.manage"))
	ai.GET("", s.AISettings).Returns(200, AISettingsAnswer{})
	ai.POST("", s.SaveAISettings).Reads(SaveAISettingsInput{}).Returns(204, nil).Problems(400, 409, 422)
	ai.GET("/instructions", s.Instructions).Returns(200, InstructionsAnswer{})
	ai.POST("/instructions", s.SaveInstructions).Reads(SaveInstructionsInput{}).Returns(204, nil).Problems(400, 422)
	ai.GET("/numbers", s.Numbers).Query(DaysQuery{}).Returns(200, NumbersAnswer{}).Problems(400)
	ai.GET("/numbers/people", s.NumbersByPerson).Query(DaysQuery{}).Returns(200, base.Page[queries.AIRequestsByPersonRow]{}).Problems(400)
	ai.POST("/unclear/forget", s.ForgetUnclear).Returns(204, nil)
	ai.GET("/providers", s.ListAIProviders).Returns(200, base.Page[AIProvider]{})
	ai.POST("/provider-order", s.OrderAIProviders).Reads(OrderAIProvidersInput{}).Returns(204, nil).Problems(400)
	ai.POST("/providers/:kind", s.SaveAIProvider).Reads(ProviderInput{}).Returns(204, nil).Problems(400, 404, 409, 422, 502)
	ai.POST("/providers/:kind/models", s.AIProviderModels).Reads(ProviderInput{}).Returns(200, base.Page[assistant.ModelInfo]{}).Problems(400, 404, 422, 502)
	ai.POST("/providers/:kind/check", s.CheckAIProvider).Reads(ProviderInput{}).Returns(204, nil).Problems(400, 404, 422, 502)
	ai.POST("/providers/:kind/remove", s.RemoveAIProvider).Returns(204, nil)
	// Every person, for their own sign-ins.
	own := scoped.Group(ConnectionsPath, middleware.Need("ai.use"))
	own.GET("", s.OwnConnections).Returns(200, base.Page[OwnConnection]{})
	own.GET("/callback", s.FinishConnection).Query(FinishConnectionQuery{}).Redirects(303)
	own.POST("/:connection/sign-in", s.StartConnection).Reads(StartConnectionInput{}).Returns(200, StartConnectionAnswer{}).Problems(400, 404, 409, 422, 502)
	own.POST("/:connection/sign-out", s.LeaveConnection).Returns(204, nil)
	// People who manage AI.
	ai.GET("/connections", s.Connections).Returns(200, ConnectionsAnswer{})
	ai.POST("/connections", s.AddConnection).Reads(ConnectionInput{}).Returns(201, AddConnectionAnswer{}).Problems(400)
	ai.POST("/connections/:connection", s.ChangeConnection).Reads(ConnectionInput{}).Returns(204, nil).Problems(400, 404)
	ai.POST("/connections/:connection/load", s.LoadConnection).Returns(204, nil).Problems(404, 409)
	ai.POST("/connections/:connection/tool", s.AllowConnectionTool).Reads(AllowConnectionToolInput{}).Returns(204, nil).Problems(400, 404)
	ai.POST("/connections/:connection/tool-roles", s.KeepConnectionTool).Reads(KeepConnectionToolInput{}).Returns(204, nil).Problems(400, 404, 409)
	ai.GET("/connection-calls", s.ToolCalls).Query(ToolCallsQuery{}).Returns(200, base.Page[ToolCall]{}).Problems(400)
	ai.POST("/connections/:connection/remove", s.RemoveConnection).Returns(204, nil).Problems(404)
	// Pilot on one project. These are apart from the board's routes, because they change nothing on it.
	scoped.POST("/projects/:key/ai", s.SetAIProject).Reads(SetAIProjectInput{}).Returns(204, nil).Problems(400, 404)
	scoped.POST("/projects/:key/summary", middleware.Need("ai.use"), s.ProjectSummary).Returns(200, ProjectSummaryAnswer{}).Problems(404, 409, 422, 429, 502)
	scoped.GET("/projects/:key/items/:item/summary", s.ItemSummary).ReturnsOneOf(200, ItemSummaryAnswer{}, NoItemSummary{}).Problems(400, 404, 409)
	scoped.POST("/projects/:key/items/:item/summary", middleware.Need("ai.use"), s.RefreshItemSummary).Reads(SummarizeItemInput{}).ReturnsOneOf(200, ItemSummaryAnswer{}, NoItemSummary{}).Problems(400, 404, 409, 422, 429, 502)
}
