package pilot

import (
	"context"

	shared "kam/internal/core/app/queries"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type (
	CopyProjectSettingsParams = queries.CopyProjectSettingsParams
	ProjectSettingsRow        = queries.ProjectSettingsRow
	SettingsRow               = queries.SettingsRow
)

func ProjectSettings(ctx context.Context, db queries.DBTX, actor uuid.UUID) ([]ProjectSettingsRow, error) {
	return queries.New(db).ProjectSettings(ctx, actor)
}

// CopyProjectSettings gives a new project what Pilot may read and change in another one.
func CopyProjectSettings(ctx context.Context, tx queries.DBTX, arg CopyProjectSettingsParams) error {
	return queries.New(tx).CopyProjectSettings(ctx, arg)
}

func Settings(ctx context.Context, db queries.DBTX) (SettingsRow, error) {
	return queries.New(db).Settings(ctx)
}

// DiscardOldSessions deletes up to a batch of web chats nobody used for 90 days, and of archived chats and sessions in
// other places that nobody used for the days in Pilot's settings. A sub session goes with its parent.
func DiscardOldSessions(ctx context.Context, db queries.DBTX) (int64, error) {
	q := queries.New(db)
	old, err := q.DiscardOldSessions(ctx, WebChats)
	if err != nil {
		return old, err
	}
	archived, err := q.DiscardArchivedSessions(ctx, WebChats)
	return old + archived, err
}

// AskOnceTime is the longest that AskOnce takes.
const AskOnceTime = aiTimeout

// AskOnce makes one model call that a person asked for about a project, for an area that keeps no session. It refuses
// with a Refusal when AI is off there or the person may not use it, and with pgx.ErrNoRows when they may not read the
// project. feature names the call in the log when it fails.
func (s Service) AskOnce(ctx context.Context, person, project uuid.UUID, feature string, request engine.Request) (string, error) {
	may, err := s.Shared().Can(ctx, shared.CanParams{PersonID: person, Permission: "pilot.use"})
	if err != nil {
		return "", err
	}
	if !may {
		return "", Refusal{Status: 403, Message: "You may not use Pilot."}
	}
	who, projects, err := s.callerOf(ctx, person)
	if err != nil {
		return "", err
	}
	for _, p := range projects {
		if p.ID != project {
			continue
		}
		if p.Mode == "off" {
			return "", errOffInProject
		}
		return s.askOnce(ctx, who, pgtype.UUID{Bytes: project, Valid: true}, feature, request)
	}
	return "", pgx.ErrNoRows
}

var errOffInProject = Refusal{Status: 409, Message: "AI is turned off in this project."}

// callerOf is the person with the projects that Pilot may read for them. It refuses when AI is off.
func (s Service) callerOf(ctx context.Context, person uuid.UUID) (engine.Caller, []queries.ProjectSettingsRow, error) {
	who := engine.Caller{Person: person}
	settings, err := s.Queries.Settings(ctx)
	if err != nil {
		return who, nil, err
	}
	if !settings.Enabled || !settings.HasProvider {
		return who, nil, Refusal{Status: 409, Message: "AI is turned off in this " + product.Name + "."}
	}
	projects, err := s.Queries.ProjectSettings(ctx, person)
	AllowProjects(&who, projects)
	LeaveOutArchived(&who, projects)
	return who, projects, err
}

// askOnce makes one model call within the allowances and records what it cost. It keeps going when the person closes the
// page, because the call is billed either way.
func (s Service) askOnce(ctx context.Context, who engine.Caller, project pgtype.UUID, feature string, request engine.Request) (string, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), AskOnceTime)
	defer cancel()
	providers, err := s.Providers(ctx, TaskSummary, "")
	if err != nil {
		return "", err
	}
	asking, err := s.Begin(ctx, &providers, who, Request{Surface: "summary", Kind: KindSummary, Project: project})
	if err != nil {
		return "", err
	}
	answer, failure := providers.Complete(ctx, request)
	asking.End(ctx, Ended(failure))
	if failure != nil {
		return "", completeProblem(feature, failure)
	}
	return answer.Text, nil
}
