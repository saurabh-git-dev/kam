package wiki

import (
	"kam/internal/core/base"
	"kam/internal/core/spec"
	"kam/internal/core/wiki/queries"
)

// Routes are the wiki and its files.
func (s Handlers) Routes(scoped *spec.Group) {
	scoped.GET("/wiki", s.WikiIndex).Returns(200, WikiIndexAnswer{})
	scoped.GET("/wiki/:page", s.WikiPage).Returns(200, WikiPageAnswer{}).Problems(404)
	scoped.POST("/wiki", s.SaveWikiPage).Reads(SaveWikiPageInput{}).Returns(201, SaveWikiPageAnswer{}).Problems(400, 403, 409).Named("createWikiPage")
	scoped.POST("/wiki/:page", s.SaveWikiPage).Reads(SaveWikiPageInput{}).Returns(200, SaveWikiPageAnswer{}).Problems(400, 403, 409).Named("updateWikiPage")
	scoped.POST("/wiki/:page/delete", s.DeleteWikiPage).Returns(204, nil).Problems(404, 409)
	scoped.POST("/wiki/:page/restore", s.RestoreWikiPage).Returns(204, nil).Problems(404)
	scoped.POST("/wiki/:page/move", s.MoveWikiPage).Reads(MoveWikiPageInput{}).Returns(204, nil).Problems(403, 404, 409)
	scoped.GET("/wiki/:page/versions", s.WikiVersions).Query(base.Paging{}).Returns(200, base.Page[queries.WikiVersionsRow]{}).Problems(404)
	scoped.GET("/wiki/:page/versions/:revision", s.WikiVersion).Returns(200, queries.WikiVersionRow{}).Problems(404)
	scoped.POST("/wiki/:page/draft", s.SyncWikiDraft).Reads(SyncWikiDraftInput{}).Returns(200, DraftState{}).Returns(204, nil).Problems(400, 404, 409, 413)
	scoped.POST("/wiki/:page/draft/discard", s.DiscardWikiDraft).Reads(DiscardWikiDraftInput{}).Returns(204, nil).Problems(404)
	scoped.GET("/wiki/:page/draft/events", s.WikiStream).Raw(200, "text/event-stream").Problems(404)
	scoped.GET("/wiki/:page/files", s.ListWikiFiles).Returns(200, base.Page[queries.ListWikiFilesRow]{}).Problems(400)
	scoped.POST("/wiki-files/attachments", s.UploadWikiFile).ReadsRaw("application/octet-stream").Query(UploadWikiFileQuery{}).Returns(201, base.Uploaded{}).Problems(400, 403, 404, 413, 503)
	scoped.POST("/wiki-files/attachments/:file/remove", s.RemoveWikiFile).Returns(204, nil).Problems(400, 404)
	scoped.POST("/files", s.UploadFileDraft).ReadsRaw("application/octet-stream").Query(UploadFileDraftQuery{}).Returns(201, base.Uploaded{}).Problems(400, 413, 503)
	scoped.POST("/files/check", s.CheckTextFiles).Reads(CheckTextFilesInput{}).Returns(200, CheckTextFilesAnswer{}).Problems(400)
	scoped.GET("/files", s.TextFiles).Query(base.IDsQuery{}).Returns(200, base.Page[queries.TextFilesRow]{})
	scoped.GET("/files/:file", s.TextFile).Query(base.FileQuery{}).Raw(200, "application/octet-stream").Raw(206, "application/octet-stream").Problems(400, 404, 502, 503)
}
