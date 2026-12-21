package items

import (
	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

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
	if input.OtherID == scope.ItemID {
		problems = append(problems, base.FieldError{Pointer: "#/otherId", Detail: "An item can't relate to itself."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if raw := c.Param("relation"); raw != "" {
		relationID, err := uuid.Parse(raw)
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		from, to, kind := relationEnds(scope.ItemID, input.OtherID, input.Kind)
		var id uuid.UUID
		err = s.Service.ChangeRelation(c.Request.Context(), scope.Actor, relationID, []uuid.UUID{to}, func(q *queries.Queries) (err error) {
			id, err = q.UpdateItemRelation(c.Request.Context(), queries.UpdateItemRelationParams{RelationID: relationID, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, SourceID: from, TargetID: to, Kind: kind})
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
	err := s.Tx(c.Request.Context(), func(tx pgx.Tx) (err error) {
		id, err = Relate(c.Request.Context(), tx, RelateParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID, OtherID: input.OtherID, Kind: input.Kind})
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
	err = s.Tx(c.Request.Context(), func(tx pgx.Tx) error {
		return Unrelate(c.Request.Context(), tx, RemoveItemRelationParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID, RelationID: id})
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

type RelationItemsQuery struct {
	Search string `json:"search,omitempty"`
}

type SaveRelationInput struct {
	OtherID uuid.UUID `json:"otherId" check:"required"`
	Kind    string    `json:"kind" check:"required" enum:"blocks,blocked_by,implements,implemented_by,related,duplicate"`
}

type SaveRelationAnswer struct {
	ID uuid.UUID `json:"id"`
}
