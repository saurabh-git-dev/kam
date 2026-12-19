package projects

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	shared "kam/internal/core/app/queries"

	"kam/internal/core/base"
	"kam/internal/core/files"
	"kam/internal/core/projects/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// exported is the part of the export that the Markdown pages need. The JSON file keeps everything.
type exported struct {
	Project struct{ Key, Name string }
	Items   []exportedItem
}

type exportedItem struct {
	Key, Title, Description, Priority, State string
	StartDate, DueDate                       *string
	CreatedBy, Module, Cycle                 *string
	ArchivedAt                               *string
	Assignees, Labels                        []string
	Links                                    []struct{ Title, URL string }
	Relations                                []struct{ Kind, Direction, Item string }
	Attachments                              []exportedFile
	Activity                                 []struct {
		At, By, Field string
		Old, New      *string
		ReplyTo       *int64
	}
}

type exportedFile struct {
	ID, Name string
	Size     int64
}

// filePath is where a file of an item is in the export. The ID keeps two files with one name apart.
func filePath(item string, f exportedFile) string {
	name := strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, f.Name)
	return path.Join("files", item, f.ID[:8]+"-"+name)
}

// Export downloads a project as a zip: project-export.json with everything, a Markdown page for each item, and the
// files unless files=false. Only people who manage the project may, and items elsewhere are named only if they may
// open them.
func (s Handlers) Export(c *gin.Context) {
	ctx := c.Request.Context()
	key := c.Param("key")
	raw, err := s.Queries.ProjectExport(ctx, queries.ProjectExportParams{Actor: base.Me(c).ID, Key: key})
	if errors.Is(err, pgx.ErrNoRows) {
		base.Problem(c, base.NotFound, "This project does not exist, or you may not export it. Only people who manage a project can.")
		return
	}
	if err != nil {
		log.Printf("Export of %s failed: %v", key, err)
		base.Problem(c, base.Internal, "The export could not be made. Try again.")
		return
	}
	var data exported
	if err := json.Unmarshal(raw, &data); err != nil {
		log.Printf("Export of %s could not be read: %v", key, err)
		base.Problem(c, base.Internal, "The export could not be made. Try again.")
		return
	}
	withFiles := c.Query("files") != "false" && s.Attachments != nil
	// Taking data out is kept in the history, like other changes in the settings.
	detail := data.Project.Key + " " + data.Project.Name
	if !withFiles {
		detail += ", without files"
	}
	if err := s.Shared().AddHistory(ctx, shared.AddHistoryParams{ActorID: support.Maybe(base.Me(c).ID), Action: "Exported a project", Detail: detail}); err != nil {
		log.Printf("Export of %s could not be written to the history: %v", key, err)
		base.Problem(c, base.Internal, "The export could not be made. Try again.")
		return
	}
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(30 * time.Minute))
	name := fmt.Sprintf("%s-export-%s.zip", data.Project.Key, time.Now().UTC().Format("20060102"))
	c.Header("Cache-Control", "private, no-store")
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	c.Status(200)

	out := zip.NewWriter(c.Writer)
	add := func(name, text string) error {
		w, err := out.Create(name)
		if err == nil {
			_, err = io.WriteString(w, text)
		}
		return err
	}
	err = add("project-export.json", string(raw))
	if err == nil {
		err = add("README.md", readme(data, withFiles))
	}
	for _, item := range data.Items {
		if err != nil {
			break
		}
		err = add(path.Join("items", item.Key+".md"), itemPage(item, withFiles))
	}
	var missing []string
	for _, item := range data.Items {
		for _, f := range item.Attachments {
			if err != nil || !withFiles {
				break
			}
			if copyErr := s.copyFile(c, out, filePath(item.Key, f), f); copyErr != nil {
				// The rest of the export is still worth having. The list says what is missing.
				missing = append(missing, filePath(item.Key, f)+": "+copyErr.Error())
			}
		}
	}
	if err == nil && len(missing) > 0 {
		err = add("MISSING-FILES.txt", "These files could not be read from storage when the export was made:\n\n"+strings.Join(missing, "\n")+"\n")
	}
	if err == nil {
		err = out.Close()
	}
	if err != nil {
		// The answer has started, so the download breaks off; the browser shows it as failed.
		log.Printf("Export of %s stopped: %v", key, err)
	}
}

func (s Handlers) copyFile(c *gin.Context, out *zip.Writer, name string, f exportedFile) error {
	resp, err := s.Attachments.Get(c.Request.Context(), f.ID)
	if err != nil {
		return errors.New("not in storage")
	}
	defer resp.Body.Close()
	w, err := out.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
	if err != nil {
		return err
	}
	_, err = io.Copy(w, io.LimitReader(resp.Body, files.AttachmentLimit))
	return err
}

func readme(data exported, withFiles bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — %s\n\nExported from "+product.Name+" on %s.\n\n", data.Project.Key, data.Project.Name, time.Now().UTC().Format("2 January 2006, 15:04 UTC"))
	b.WriteString("- `project-export.json` holds everything: statuses, labels, modules, cycles, fields, members and every item with its history.\n")
	b.WriteString("- `items/` has one Markdown page for each item.\n")
	if withFiles {
		b.WriteString("- `files/` has the attached files, by item.\n")
	} else {
		b.WriteString("- Files are not included in this export; their names are listed on the items.\n")
	}
	b.WriteString("\nItems in other projects that the person exporting could not open are written as `hidden`.\n\n## Items\n\n")
	for _, item := range data.Items {
		fmt.Fprintf(&b, "- [%s](items/%s.md) %s · %s\n", item.Key, item.Key, oneLine(item.Title), item.State)
	}
	return b.String()
}

func itemPage(item exportedItem, withFiles bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s\n\n", item.Key, oneLine(item.Title))
	row := func(name, value string) {
		if value != "" {
			fmt.Fprintf(&b, "- **%s:** %s\n", name, value)
		}
	}
	row("Status", item.State)
	if item.Priority != "none" {
		row("Priority", item.Priority)
	}
	row("Assigned", strings.Join(item.Assignees, ", "))
	row("Labels", strings.Join(item.Labels, ", "))
	row("Start", text(item.StartDate))
	row("Due", text(item.DueDate))
	row("Module", text(item.Module))
	row("Cycle", text(item.Cycle))
	row("Created by", text(item.CreatedBy))
	if item.ArchivedAt != nil {
		row("Archived", day(*item.ArchivedAt))
	}
	for _, r := range item.Relations {
		row(r.Kind+" ("+r.Direction+")", r.Item)
	}
	if item.Description != "" {
		fmt.Fprintf(&b, "\n%s\n", strings.TrimSpace(item.Description))
	}
	if len(item.Links) > 0 {
		b.WriteString("\n## Links\n\n")
		for _, l := range item.Links {
			fmt.Fprintf(&b, "- [%s](%s)\n", oneLine(l.Title), l.URL)
		}
	}
	if len(item.Attachments) > 0 {
		b.WriteString("\n## Files\n\n")
		for _, f := range item.Attachments {
			if withFiles {
				fmt.Fprintf(&b, "- [%s](../%s)\n", oneLine(f.Name), filePath(item.Key, f))
			} else {
				fmt.Fprintf(&b, "- %s\n", oneLine(f.Name))
			}
		}
	}
	comments, history := 0, 0
	for _, a := range item.Activity {
		if a.Field == "comment" {
			comments++
		} else {
			history++
		}
	}
	if comments > 0 {
		b.WriteString("\n## Comments\n")
		for _, a := range item.Activity {
			if a.Field != "comment" {
				continue
			}
			reply := ""
			if a.ReplyTo != nil {
				reply = " (reply)"
			}
			fmt.Fprintf(&b, "\n**%s**, %s%s\n\n%s\n", a.By, day(a.At), reply, strings.TrimSpace(text(a.New)))
		}
	}
	if history > 0 {
		b.WriteString("\n## History\n\n")
		for _, a := range item.Activity {
			if a.Field == "comment" || a.Field == "description" {
				continue
			}
			change := oneLine(text(a.New))
			if before := oneLine(text(a.Old)); before != "" {
				change = before + " → " + change
			}
			change = support.Cut(change, 200)
			fmt.Fprintf(&b, "- %s · %s · %s: %s\n", day(a.At), a.By, a.Field, change)
		}
	}
	return b.String()
}

func text(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// day shortens a time from the JSON to its day and minute.
func day(at string) string {
	if t, err := time.Parse(time.RFC3339Nano, at); err == nil {
		return t.UTC().Format("2006-01-02 15:04")
	}
	return at
}

// ExportQuery is the query that Export reads.
type ExportQuery struct {
	Files string `json:"files,omitempty"`
}
