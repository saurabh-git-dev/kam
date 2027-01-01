package slack

import (
	"context"
	"errors"
	"fmt"
	"io"
	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
	"log"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Slack files are attached only when someone saves the message they belong to. Slack waits three seconds for an
// answer, so the click stores the file IDs and Slack's file job fetches the files afterwards.
const slackFileAttempts = 5

// slackFileProblem is a reason that trying again will not fix. The person who asked gets to read it.
type slackFileProblem struct {
	message   string
	wholeItem bool
}

func (p slackFileProblem) Error() string { return p.message }

func (h Service) FetchFile(ctx context.Context) (bool, error) {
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
	token, err := h.open(connection.SealedToken, TokenScope)
	if err != nil {
		return true, err
	}
	_, wait := h.files.FileLimits()
	download, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	err = h.saveSlackFile(download, string(token), job)
	if err == nil {
		return true, nil
	}
	var problem slackFileProblem
	if !errors.As(err, &problem) {
		h.plug.SaveError(ctx, "Fetching a file", err)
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
	key, number, err := h.items.ItemKey(ctx, gone.ItemID)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil // The item is gone, and its files with it.
	}
	if err != nil {
		return true, err
	}
	text := fmt.Sprintf("%s-%d was saved without %s. %s", key, number, support.Plural(int(gone.Files), "file"), problem.message)
	return true, kit.SendDM(ctx, kit.Client, string(token), gone.SlackUserID, support.H{"text": slackEscape(text), "unfurl_links": false, "unfurl_media": false})
}

// slackFileInfo is a file as Slack's files.info gives it.
type slackFileInfo struct {
	slackFile
	URL  string `json:"url_private_download"`
	View string `json:"url_private"`
}

// address is where Slack gives the content of the file, or empty when Slack has none.
func (file slackFileInfo) address() string {
	switch {
	case !file.inSlack():
		return ""
	case file.URL == "":
		return file.View
	}
	return file.URL
}

func readFileInfo(ctx context.Context, token, id string) (slackFileInfo, error) {
	var info struct {
		File slackFileInfo `json:"file"`
	}
	err := kit.Call(ctx, kit.Client, token, http.MethodGet, "files.info?file="+url.QueryEscape(id), nil, &info)
	return info.File, err
}

// slackFileGone says whether Slack refused a file because it no longer gives it to kam's app.
func slackFileGone(err error) bool {
	refused, ok := errors.AsType[kit.APIError](err)
	return ok && (refused == "file_not_found" || refused == "file_deleted" || refused == "access_denied" || refused == "not_visible")
}

func (h Service) saveSlackFile(ctx context.Context, token string, job queries.LeaseSlackFileRow) error {
	file, err := readFileInfo(ctx, token, job.FileID)
	if refused, ok := errors.AsType[kit.APIError](err); ok && refused == "missing_scope" {
		return slackFileProblem{"I'm not allowed to read files yet. An " + product.Name + " admin can allow it under Workspace Settings → Integrations → Slack: choose Update Slack app, then Reinstall.", true}
	}
	if slackFileGone(err) {
		return slackFileProblem{"A file was deleted in Slack, or I can't open it.", false}
	}
	if err != nil {
		return err
	}
	name := h.slackFileName(file.Name)
	if name == "" {
		name = h.slackFileName(file.Title)
	}
	if name == "" {
		name = "Slack file"
	}
	if limit, _ := h.files.FileLimits(); file.Size > limit {
		return slackFileProblem{"“" + name + "” is larger than 200 MB.", false}
	}
	address := file.address()
	if address == "" {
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
		secret, err := support.HoldsSecret(io.NewSectionReader(received, 0, received.Size))
		if err != nil {
			return err
		}
		if secret {
			return slackFileProblem{"“" + name + "” seems to contain a password or key, so I left it out. You can still upload it in " + product.Name + ".", false}
		}
	}
	id, err := h.files.PutFile(ctx, received)
	if err != nil {
		return err
	}
	attached, err := h.attach(ctx, job.ID, host.Attachment{ID: id, Name: name, Size: received.Size, MediaType: received.MediaType, Digest: received.Digest})
	if err == nil && !attached {
		// The comment was deleted or access was lost in the meantime.
		return h.files.DeleteObject(context.WithoutCancel(ctx), id)
	}
	return err
}

// attach stops the file waiting and adds it to its item, together: without access it is only dropped.
func (h Service) attach(ctx context.Context, job int64, file host.Attachment) (bool, error) {
	var attached bool
	err := h.plug.Host.InTx(ctx, func(work host.Tx) error {
		taken, err := h.store.WithTx(work.Tx()).TakeSlackFile(ctx, job)
		if errors.Is(err, pgx.ErrNoRows) {
			return errAnswered
		}
		if err != nil {
			return err
		}
		file.Item, file.Comment = taken.ItemID, taken.CommentID
		attached, err = work.As(taken.ActorID).Files.Attach(ctx, file)
		return err
	})
	if errors.Is(err, errAnswered) {
		return false, nil
	}
	return attached, err
}

func (h Service) slackFileName(name string) string {
	if name = support.FileName(name); !h.files.ValidFileName(name) {
		return ""
	}
	return name
}

func slackFileHost(address *url.URL) bool {
	return address.Scheme == "https" && address.User == nil && address.Port() == "" && strings.HasSuffix(address.Hostname(), ".slack.com")
}

// DownloadFile receives a file from Slack, up to the largest that kam keeps.
func (h Service) DownloadFile(ctx context.Context, token, address, mimeType string) (host.ReceivedFile, error) {
	content, err := openSlackFile(ctx, token, address, mimeType)
	if err != nil {
		return host.ReceivedFile{}, err
	}
	defer content.Close()
	limit, _ := h.files.FileLimits()
	return h.files.ReceiveFile(http.MaxBytesReader(nil, content, limit))
}

// openSlackFile sends the bot token, so it only ever talks to Slack.
func openSlackFile(ctx context.Context, token, address, mimeType string) (io.ReadCloser, error) {
	parsed, err := url.Parse(address)
	if err != nil || !slackFileHost(parsed) {
		return nil, errors.New("Slack returned an unexpected file address")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, errors.New("Slack returned an unexpected file address")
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
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		if response.StatusCode == http.StatusTooManyRequests {
			return nil, kit.APIError("ratelimited")
		}
		return nil, fmt.Errorf("Slack file download returned %d", response.StatusCode)
	}
	// Without permission Slack answers with its sign-in page instead of an error.
	kind, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if kind == "text/html" && mimeType != "text/html" {
		response.Body.Close()
		return nil, errors.New("Slack returned a page instead of a file")
	}
	return response.Body, nil
}
