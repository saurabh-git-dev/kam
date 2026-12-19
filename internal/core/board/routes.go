package board

import (
	"kam/internal/core/base"
	"kam/internal/core/spec"
	"strings"
)

// Routes are a project's board: its states, labels, fields, views, templates, cycles and modules.
func (s Handlers) Routes(g *spec.Group) {
	// The web app's client has these under projects, as before they had a folder of their own.
	g = g.In("projects")
	g.Named(Field{}, "ProjectsField")
	g.GET("/icons", s.Icons).Returns(200, IconsAnswer{})
	g.GET("/projects/:key/board", s.Board).Query(BoardQuery{}).Returns(200, BoardAnswer{}).Problems(400, 404)
	g.GET("/projects/:key/states/:id/items", s.StateItems).Returns(200, StateItemsAnswer{}).Problems(404)
	g.POST("/projects/:key/blocked-rule", s.SetBlockedRule).Reads(SetBlockedRuleInput{}).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/fields", s.SaveField).Reads(SaveFieldInput{}).Returns(201, SaveFieldAnswer{}).Problems(400, 404).Named("addField")
	g.POST("/projects/:key/fields/:id", s.SaveField).Reads(SaveFieldInput{}).Returns(200, SaveFieldAnswer{}).Problems(400, 404).Named("updateField")
	g.POST("/projects/:key/views", s.CreateView).Reads(ViewInput{}).Returns(200, SaveViewAnswer{}).Problems(400, 409).Is(base.Personal)
	g.PUT("/projects/:key/views/:id", s.UpdateView).Reads(ViewInput{}).Returns(204, nil).Problems(400, 404, 409).Is(base.Personal)
	g.POST("/projects/:key/views/:id/remove", s.DeleteView).Returns(204, nil).Problems(400).Is(base.Personal)
	g.PUT("/projects/:key/views/chosen", s.ChooseView).Reads(ChooseViewInput{}).Returns(204, nil).Problems(400, 404).Is(base.Personal)
	for _, kind := range []string{"states", "labels"} {
		prefix := "/projects/:key/" + kind + "/:id"
		g.POST(prefix, s.EditWorkflow(kind == "labels", false)).Reads(EditWorkflowInput{}).Returns(204, nil).Problems(400, 409).Named("update" + workflowName(kind))
		g.POST(prefix+"/remove", s.EditWorkflow(kind == "labels", true)).Reads(EditWorkflowInput{}).Returns(204, nil).Problems(400, 409).Named("remove" + workflowName(kind))
	}
	g.POST("/projects/:key/states", s.CreateState).Reads(CreateStateInput{}).Returns(201, CreateStateAnswer{}).Problems(400)
	g.POST("/projects/:key/labels", s.CreateLabel).Reads(CreateLabelInput{}).Returns(201, CreateLabelAnswer{}).Problems(400)
	g.POST("/projects/:key/labels/restore", s.RestoreLabels).Returns(200, RestoreLabelsAnswer{})
	g.POST("/projects/:key/templates", s.SaveTemplate).Reads(SaveTemplateInput{}).Returns(201, CreateTemplateAnswer{}).Problems(400).Named("addTemplate")
	g.POST("/projects/:key/templates/:id", s.SaveTemplate).Reads(SaveTemplateInput{}).Returns(204, nil).Problems(400).Named("updateTemplate")
	g.POST("/projects/:key/templates/:id/remove", s.DeleteTemplate).Returns(204, nil).Problems(400)
	g.POST("/projects/:key/cycles", s.SaveCycle).Reads(SaveCycleInput{}).Returns(201, SaveCycleAnswer{}).Returns(204, nil).Problems(400).Named("addCycle")
	g.POST("/projects/:key/cycles/:cycle", s.SaveCycle).Reads(SaveCycleInput{}).Returns(201, SaveCycleAnswer{}).Returns(204, nil).Problems(400).Named("updateCycle")
	g.POST("/projects/:key/cycles/:cycle/remove", s.DeletePlan("cycle")).Returns(204, nil).Problems(400).Named("deleteCycle")
	g.POST("/projects/:key/cycle-items", s.MoveCycleItems).Reads(MoveCycleItemsInput{}).Returns(204, nil).Problems(400, 404)
	g.POST("/projects/:key/modules", s.SaveModule).Reads(SaveModuleInput{}).Returns(201, SaveModuleAnswer{}).Returns(204, nil).Problems(400).Named("addModule")
	g.POST("/projects/:key/modules/:module", s.SaveModule).Reads(SaveModuleInput{}).Returns(201, SaveModuleAnswer{}).Returns(204, nil).Problems(400).Named("updateModule")
	g.POST("/projects/:key/modules/:module/remove", s.DeletePlan("module")).Returns(204, nil).Problems(400).Named("deleteModule")
	g.POST("/projects/:key/modules/:module/items", s.SetModuleItems).Reads(SetModuleItemsInput{}).Returns(204, nil).Problems(400, 404)
}

// workflowName is states or labels as an operation names it: States, Labels.
func workflowName(kind string) string {
	return strings.ToUpper(kind[:1]) + kind[1:]
}
