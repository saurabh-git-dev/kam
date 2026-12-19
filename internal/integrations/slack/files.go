package slack

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/jackc/pgx/v5"
)

// Slack files are attached only when someone saves the message they belong to. Slack waits three seconds for an
// answer, so the click stores the file IDs (core does, for now) and the job of core's file work fetches the files
// afterwards, with FetchFile.
const slackFileAttempts = 5

// slackFileProblem is a reason that trying again will not fix. The person who asked gets to read it.
type slackFileProblem struct {
	message   string
	wholeItem bool
}

func (p slackFileProblem) Error() string { return p.message }

// fetchFile is the file work of the chat point: it fetches one file for the kam of the Plug.
func fetchFile(p *provider.Plug) func(context.Context) (bool, error) {
	return Bind(p).FetchFile
}

// FetchFile fetches one waiting file and attaches it, and says whether there was one.
func (h Hub) FetchFile(ctx context.Context) (bool, error) {
	job, err := h.store.LeaseSlackFile(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	connection, err := h.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		return true, err
	}
	token, err := h.open(connection.EncryptedToken, TokenScope)
	if err != nil {
		return true, err
	}
	_, wait := h.core.FileLimits()
	download, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	err = h.saveSlackFile(download, string(token), job)
	if err == nil {
		return true, nil
	}
	var problem slackFileProblem
	if !errors.As(err, &problem) {
		h.plug.Note(ctx, "Fetching a file", err)
		if job.Attempts < slackFileAttempts {
			return true, errors.Join(err, h.store.RetrySlackFile(ctx, job.ID))
		}
		log.Printf("Giving up on a Slack file: %v", err)
		problem.message = "I couldn't fetch a file from Slack."
	}
	gone, err := h.store.GiveUpSlackFiles(ctx, queries.GiveUpSlackFilesParams{ID: job.ID, WholeItem: problem.wholeItem})
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil // Nobody is left to tell.
	}
	if err != nil {
		return true, err
	}
	key, number, err := h.core.ItemKey(ctx, gone.ItemID)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil // The item is gone, and its files with it.
	}
	if err != nil {
		return true, err
	}
	text := fmt.Sprintf("%s-%d was saved without %s. %s", key, number, support.Plural(int(gone.Files), "file"), problem.message)
	return true, kit.SendDM(ctx, kit.Client, string(token), gone.SlackUserID, support.H{"text": slackEscape(text), "unfurl_links": false, "unfurl_media": false})
}

func (h Hub) saveSlackFile(ctx context.Context, token string, job queries.LeaseSlackFileRow) error {
	var info struct {
		File struct {
			Name     string `json:"name"`
			Title    string `json:"title"`
			Size     int64  `json:"size"`
			Mode     string `json:"mode"`
			MimeType string `json:"mimetype"`
			URL      string `json:"url_private_download"`
			View     string `json:"url_private"`
		} `json:"file"`
	}
	err := kit.Call(ctx, kit.Client, token, http.MethodGet, "files.info?file="+url.QueryEscape(job.FileID), nil, &info)
	if refused, ok := errors.AsType[kit.APIError](err); ok {
		switch refused {
		case "missing_scope":
			return slackFileProblem{"I'm not allowed to read files yet. An " + product.Name + " admin can allow it under Workspace Settings → Integrations → Slack: choose Update Slack app, then Reinstall.", true}
		case "file_not_found", "file_deleted", "access_denied", "not_visible":
			return slackFileProblem{"A file was deleted in Slack, or I can't open it.", false}
		}
	}
	if err != nil {
		return err
	}
	file := info.File
	name := h.slackFileName(file.Name)
	if name == "" {
		name = h.slackFileName(file.Title)
	}
	if name == "" {
		name = "Slack file"
	}
	if limit, _ := h.core.FileLimits(); file.Size > limit {
		return slackFileProblem{"“" + name + "” is larger than 200 MB.", false}
	}
	address := file.URL
	if address == "" {
		address = file.View
	}
	if file.Mode == "external" || address == "" {
		return slackFileProblem{"“" + name + "” is not stored in Slack.", false}
	}
	received, err := h.DownloadFile(ctx, token, address, file.MimeType)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return slackFileProblem{"“" + name + "” is larger than 200 MB.", false}
		}
		return err
	}
	defer received.Discard()
	if strings.HasPrefix(received.MediaType, "text/") {
		secret, err := h.holdsSecret(io.NewSectionReader(received, 0, received.Size))
		if err != nil {
			return err
		}
		if secret {
			return slackFileProblem{"“" + name + "” seems to contain a password or key, so I left it out. You can still upload it in " + product.Name + ".", false}
		}
	}
	id, err := h.core.PutFile(ctx, received)
	if err != nil {
		return err
	}
	attached, err := h.attach(ctx, job.ID, chat.Attachment{ID: id, Name: name, Size: received.Size, MediaType: received.MediaType, Digest: received.Digest})
	if err == nil && !attached {
		// The comment was deleted or access was lost in the meantime.
		return h.core.DeleteObject(context.WithoutCancel(ctx), id)
	}
	return err
}

// attach stops the file waiting and adds it to its item, together: without access it is only dropped.
func (h Hub) attach(ctx context.Context, job int64, file chat.Attachment) (bool, error) {
	tx, err := h.plug.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	taken, err := h.store.WithTx(tx).TakeSlackFile(ctx, job)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	file.Item, file.Comment, file.By = taken.ItemID, taken.CommentID, taken.Actor
	attached, err := h.core.Attach(ctx, tx, file)
	if err != nil {
		return false, err
	}
	return attached, tx.Commit(ctx)
}

func (h Hub) slackFileName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || unicode.IsControl(r) {
			return '-'
		}
		return r
	}, strings.TrimSpace(strings.ToValidUTF8(name, "")))
	if name = support.Cut(support.ScrubSecrets(name), 200); !h.core.ValidFileName(name) {
		return ""
	}
	return name
}

func slackFileHost(address *url.URL) bool {
	return address.Scheme == "https" && address.User == nil && address.Port() == "" && strings.HasSuffix(address.Hostname(), ".slack.com")
}

// DownloadFile sends the bot token, so it only ever talks to Slack.
func (h Hub) DownloadFile(ctx context.Context, token, address, mimeType string) (chat.ReceivedFile, error) {
	parsed, err := url.Parse(address)
	if err != nil || !slackFileHost(parsed) {
		return chat.ReceivedFile{}, errors.New("Slack returned an unexpected file address")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return chat.ReceivedFile{}, errors.New("Slack returned an unexpected file address")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := http.Client{Transport: kit.Client.Transport, CheckRedirect: func(next *http.Request, via []*http.Request) error {
		if len(via) > 3 || !slackFileHost(next.URL) {
			return errors.New("Slack redirected a file download")
		}
		return nil
	}}
	response, err := client.Do(req)
	if err != nil {
		return chat.ReceivedFile{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return chat.ReceivedFile{}, fmt.Errorf("Slack file download returned %d", response.StatusCode)
	}
	// Without permission Slack answers with its sign-in page instead of an error.
	kind, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if kind == "text/html" && mimeType != "text/html" {
		return chat.ReceivedFile{}, errors.New("Slack returned a page instead of a file")
	}
	limit, _ := h.core.FileLimits()
	return h.core.ReceiveFile(http.MaxBytesReader(nil, response.Body, limit))
}

// holdsSecret reads the text in overlapping parts, so a secret across two parts is still found.
func (h Hub) holdsSecret(text io.Reader) (bool, error) {
	const part, overlap = 1 << 20, 4 << 10
	buffer, kept := make([]byte, part+overlap), 0
	for {
		n, err := io.ReadFull(text, buffer[kept:])
		chunk := strings.ToValidUTF8(string(buffer[:kept+n]), " ")
		if support.ScrubSecrets(chunk) != chunk || h.core.LeaveOutSecrets(chunk) != chunk {
			return true, nil
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		kept = copy(buffer, buffer[kept+n-overlap:kept+n])
	}
}
