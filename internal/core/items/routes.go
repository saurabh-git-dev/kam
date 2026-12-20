package items

import (
	"kam/internal/core/base"
	"kam/internal/core/items/queries"
	"kam/internal/core/spec"
	"kam/internal/platform/linkpreview"
)

// SearchRoutes find work items anywhere in the workspace.
func (s Handlers) SearchRoutes(scoped *spec.Group) {
	scoped.GET("/search", s.SearchItems).Query(SearchItemsQuery{}).Returns(200, SearchItemsAnswer{}).Problems(400)
	scoped.GET("/item-references", s.ItemReferences).Query(ItemReferencesQuery{}).Returns(200, base.Page[queries.ItemReferencesRow]{}).Problems(400)
	scoped.POST("/link-preview", PreviewLink(linkpreview.New())).In("items").Reads(PreviewLinkInput{}).Returns(200, PreviewLinkAnswer{})
}

// Routes are the work items of a project.
func (s Handlers) Routes(g *spec.Group) {
	g.GET("/projects/:key/relation-items", s.RelationItems).Query(RelationItemsQuery{}).Returns(200, base.Page[queries.ExternalRelationItemsRow]{})
	g.GET("/projects/:key/items/:item", s.ItemDetails).Returns(200, ItemAnswer{})
	g.GET("/projects/:key/items/:item/comments", s.ItemComments).Query(PageQuery{}).Returns(200, ItemCommentsAnswer{}).Problems(400, 404)
	g.GET("/projects/:key/items/:item/activities", s.ItemActivities).Query(PageQuery{}).Returns(200, ItemActivitiesAnswer{}).Problems(400, 404)
	g.GET("/projects/:key/items/:item/activities/:entry", s.DescriptionChange).Returns(200, queries.DescriptionChangeRow{}).Problems(400, 404)
	g.POST("/projects/:key/items/:item/viewed", s.ViewItem).Returns(204, nil).Is(base.Personal, base.OpenWhenArchived)
	g.POST("/projects/:key/items/:item", s.EditItem).Reads(EditItemInput{}).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/items/:item/description", s.SaveDescription).Reads(SaveDescriptionInput{}).Returns(204, nil).Problems(400, 409)
	g.POST("/projects/:key/items/:item/fields/:field", s.SetItemField).Reads(SetItemFieldInput{}).Returns(204, nil).Problems(400, 404)
	g.POST("/projects/:key/items/:item/labels", s.SetLabel).Reads(SetLabelInput{}).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/items/:item/links", s.SaveItemLink).Reads(SaveItemLinkInput{}).Returns(200, SaveItemLinkAnswer{}).Problems(400)
	g.POST("/projects/:key/items/:item/links/:link/remove", s.RemoveItemLink).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/items/:item/attachments", s.UploadAttachment).ReadsRaw("application/octet-stream").Query(UploadAttachmentQuery{}).Returns(201, base.Uploaded{}).Problems(400, 404, 413, 503)
	g.GET("/projects/:key/items/:item/attachments/:attachment", s.DownloadAttachment).Query(base.FileQuery{}).Raw(200, "application/octet-stream").Raw(206, "application/octet-stream").Problems(400, 404, 502, 503)
	g.POST("/projects/:key/items/:item/attachments/:attachment/remove", s.RemoveAttachment).Returns(204, nil).Problems(400, 503)
	g.POST("/projects/:key/items/:item/attachments/:attachment/restore", s.RestoreAttachment).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/items/:item/children", s.AddItem).Reads(AddItemInput{}).Returns(201, queries.AddItemRow{}).Problems(400).Named("addChildItem")
	g.POST("/projects/:key/items/:item/parent", s.SetItemParent).Reads(SetItemParentInput{}).Returns(204, nil).Problems(400, 409)
	g.POST("/projects/:key/items/:item/relations", s.SaveRelation).Reads(SaveRelationInput{}).Returns(201, SaveRelationAnswer{}).Problems(400).Named("addRelation")
	g.POST("/projects/:key/items/:item/relations/:relation", s.SaveRelation).Reads(SaveRelationInput{}).Returns(200, SaveRelationAnswer{}).Problems(400).Named("updateRelation")
	g.POST("/projects/:key/items/:item/relations/:relation/remove", s.RemoveRelation).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/items/:item/comments", s.Comment).Reads(CommentInput{}).Returns(201, nil).Problems(400)
	g.POST("/projects/:key/items/:item/comments/:comment", s.ChangeComment(false)).Reads(EditCommentInput{}).Returns(204, nil).Problems(400).Named("editComment")
	g.POST("/projects/:key/items/:item/comments/:comment/reactions", s.React).Reads(ReactInput{}).Returns(204, nil).Problems(400, 404)
	g.POST("/projects/:key/items/:item/comments/:comment/restore", s.CommentChange(false)).Returns(204, nil).Problems(400, 404).Named("restoreComment")
	g.POST("/projects/:key/items/:item/comments/:comment/purge", s.CommentChange(true)).Returns(204, nil).Problems(400, 404).Named("purgeComment")
	g.GET("/projects/:key/items/:item/versions", s.TextVersions).Query(TextVersionsQuery{}).Returns(200, TextVersionsAnswer{}).Problems(400, 404)
	g.POST("/projects/:key/items/:item/comments/:comment/remove", s.ChangeComment(true)).Reads(EditCommentInput{}).Returns(204, nil).Problems(400).Named("removeComment")
	g.POST("/projects/:key/bulk-properties", s.BulkEditProperties).Reads(BulkEditPropertiesInput{}).Returns(204, nil).Problems(400, 404)
	g.POST("/projects/:key/bulk-move", s.BulkMove).Reads(BulkMoveInput{}).Returns(204, nil).Problems(400, 404, 409)
	g.POST("/projects/:key/items", s.AddItem).Reads(AddItemInput{}).Returns(201, queries.AddItemRow{}).Problems(400).Named("addItem")
	g.POST("/projects/:key/items/:item/duplicate", s.ResolveDuplicate).Reads(ResolveDuplicateInput{}).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/items/:item/snooze", s.SnoozeItem).Reads(SnoozeItemInput{}).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/items/:item/move", s.MoveItem).Reads(MoveItemInput{}).Returns(204, nil).Problems(400, 404, 409)
	g.GET("/projects/:key/items/:item/move-options", s.MoveOptions).Query(MoveOptionsQuery{}).Returns(200, MoveOptionsAnswer{}).Problems(400, 404)
	g.POST("/projects/:key/items/:item/move-to-project", s.MoveToProject).Reads(MoveToProjectInput{}).Returns(200, MoveToProjectAnswer{}).Problems(400, 404)
	g.POST("/projects/:key/items/:item/place", s.PlaceItem).Reads(PlaceItemInput{}).Returns(204, nil).Problems(400, 404, 409)
	g.POST("/projects/:key/items/:item/assignees", s.SetItemAssignee).Reads(SetItemAssigneeInput{}).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/items/:item/watch", s.WatchItem).Reads(WatchItemInput{}).Returns(204, nil).Problems(400).Is(base.OpenWhenArchived)
	g.POST("/projects/:key/archive", s.ArchiveItems).Reads(ArchiveItemsInput{}).Returns(204, nil).Problems(400, 404)
	g.POST("/projects/:key/items/:item/planning", s.PlanItem).Reads(PlanItemInput{}).Returns(204, nil).Problems(400)
}
