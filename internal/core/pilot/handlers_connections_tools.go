package pilot

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"kam/internal/core/base"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/outside"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Who can use each tool of another service, and what Pilot did with the tools.

// toolRoles reads the roles each tool is kept to. A tool that is missing is for everyone who may use the service.
func toolRoles(raw []byte) (map[string][]string, error) {
	roles := map[string][]string{}
	if len(raw) == 0 {
		return roles, nil
	}
	return roles, json.Unmarshal(raw, &roles)
}

// KeepConnectionTool keeps one tool to some roles. No roles opens it to everyone who may use the service again.
func (s Handlers) KeepConnectionTool(c *gin.Context) {
	id, ok := base.SettingsID(c, "connection")
	var in KeepConnectionToolInput
	if !ok || !base.Bind(c, &in) {
		return
	}
	roles := slices.Compact(slices.Sorted(slices.Values(in.Roles)))
	if s.SettingsChange(c, "Chose who can use a tool of Pilot", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		row, err := q.PilotConnection(ctx, id)
		if err != nil {
			return "", err
		}
		var tools []outside.Tool
		if err := json.Unmarshal(row.Tools, &tools); err != nil {
			return "", err
		}
		i := slices.IndexFunc(tools, func(t outside.Tool) bool { return t.Name == in.Name })
		if i < 0 {
			return "", pgx.ErrNoRows
		}
		if err := q.ClearPilotConnectionToolAccess(ctx, queries.ClearPilotConnectionToolAccessParams{ConnectionID: id, Tool: in.Name}); err != nil {
			return "", err
		}
		if len(roles) > 0 {
			count, err := q.AddPilotConnectionToolAccess(ctx, queries.AddPilotConnectionToolAccessParams{ConnectionID: id, Tool: in.Name, Roles: roles})
			if err != nil {
				return "", err
			}
			// Root can use every tool, so it is no choice here.
			if count != int64(len(roles)) {
				return "", support.Kept("Choose roles that exist, other than root.")
			}
		}
		return row.Name + ": " + tools[i].Title, nil
	}) {
		c.Status(204)
	}
}

// ToolCalls lists what Pilot called at other services, newest first, for one service or for all.
func (s Handlers) ToolCalls(c *gin.Context) {
	var connection pgtype.UUID
	if value := c.Query("connection"); value != "" && connection.Scan(value) != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	before, ok := base.NumberCursor(c)
	if !ok {
		return
	}
	rows, err := s.Queries.PilotToolCalls(c.Request.Context(), queries.PilotToolCallsParams{ConnectionID: connection, Before: before})
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	list := make([]ToolCall, len(rows))
	for i, row := range rows {
		list[i] = ToolCall{ID: row.ID, At: row.At.Time, Connection: row.ConnectionID, ConnectionName: row.ConnectionName, Tool: row.Tool,
			ToolTitle: row.ToolTitle, Outcome: row.Outcome, Person: row.PersonID, PersonName: row.PersonName}
	}
	next := ""
	if len(rows) > 0 {
		next = base.NextNumber(len(rows) == 100, rows[len(rows)-1].ID)
	}
	base.List(c, list, next)
}

// KeepConnectionToolInput keeps one tool of a service to some roles. No roles is everyone who may use the service.
type KeepConnectionToolInput struct {
	Name  string   `json:"name" check:"max=4000"`
	Roles []string `json:"roles" check:"max=100"`
}

// ToolCallsQuery picks the calls of one service.
type ToolCallsQuery struct {
	base.Paging
	Connection string `json:"connection,omitempty" format:"uuid"`
}

// ToolCall is one call that Pilot made, or was refused, to a tool of another service. What was sent and answered is
// never kept. A service or person that is gone has no id any more.
type ToolCall struct {
	ID             int64       `json:"id"`
	At             time.Time   `json:"at"`
	Connection     pgtype.UUID `json:"connection"`
	ConnectionName string      `json:"connectionName"`
	Tool           string      `json:"tool"`
	ToolTitle      string      `json:"toolTitle"`
	Outcome        string      `json:"outcome" enum:"allowed,refused,failed"`
	Person         pgtype.UUID `json:"person"`
	PersonName     string      `json:"personName"`
}
