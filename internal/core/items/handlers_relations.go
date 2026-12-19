package items

import (
	"bytes"

	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RelationItems answers the relation editor: up to a page of open items in other projects the caller can link,
// best matches first for what was typed in ?search.
func (s Handlers) RelationItems(c *gin.Context) {
	person := base.Me(c)
	rows, err := s.Queries.ExternalRelationItems(c.Request.Context(), queries.ExternalRelationItemsParams{Key: c.Param("key"), Actor: person.ID, Candidates: true, Search: c.Query("search")})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, rows, "")
}

func (s Handlers) SaveRelation(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input SaveRelationInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	from, to := scope.ItemID, input.OtherID
	if from == to {
		problems = append(problems, base.FieldError{Pointer: "#/otherId", Detail: "An item can't relate to itself."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	switch input.Kind {
	case "blocked_by", "implemented_by":
		from, to = to, from
		if input.Kind == "blocked_by" {
			input.Kind = "blocks"
		} else {
			input.Kind = "implements"
		}
	case "related", "duplicate":
		if bytes.Compare(from[:], to[:]) > 0 {
			from, to = to, from
		}
	}
	if raw := c.Param("relation"); raw != "" {
		relationID, err := uuid.Parse(raw)
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		var id uuid.UUID
		err = s.Service.ChangeRelation(c.Request.Context(), scope.Actor, relationID, []uuid.UUID{to}, func(q *queries.Queries) (err error) {
			id, err = q.UpdateItemRelation(c.Request.Context(), queries.UpdateItemRelationParams{RelationID: relationID, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, SourceID: from, TargetID: to, Kind: input.Kind})
			return err
		})
		if err != nil {
			base.PlanningError(c, err)
			return
		}
		c.JSON(200, SaveRelationAnswer{ID: id})
		return
	}
	var id uuid.UUID
	err := s.Service.ChangeRelation(c.Request.Context(), scope.Actor, uuid.Nil, []uuid.UUID{to}, func(q *queries.Queries) (err error) {
		id, err = q.AddItemRelation(c.Request.Context(), queries.AddItemRelationParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, SourceID: from, TargetID: to, Kind: input.Kind})
		return err
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.Created(c, "/api/v1/projects/"+scope.Key+"/items/"+scope.ItemID.String(), SaveRelationAnswer{ID: id})
}

func (s Handlers) RemoveRelation(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("relation"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	err = s.Service.ChangeRelation(c.Request.Context(), scope.Actor, id, nil, func(q *queries.Queries) error {
		_, err := q.RemoveItemRelation(c.Request.Context(), queries.RemoveItemRelationParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID, RelationID: id})
		return err
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// RelationItemsQuery is the query that RelationItems reads.
type RelationItemsQuery struct {
	Search string `json:"search,omitempty"`
}

// SaveRelationInput is what SaveRelation reads.
type SaveRelationInput struct {
	OtherID uuid.UUID `json:"otherId" check:"required"`
	Kind    string    `json:"kind" check:"required" enum:"blocks,blocked_by,implements,implemented_by,related,duplicate"`
}

// SaveRelationAnswer is what SaveRelation answers.
type SaveRelationAnswer struct {
	ID uuid.UUID `json:"id"`
}
