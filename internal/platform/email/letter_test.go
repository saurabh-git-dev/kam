package email

import (
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestLetter(t *testing.T) {
	letter := Letter{Brand: "Acme <b>", Logo: "https://acme.test/icon-192.png", Site: "acme.test", Kind: "Reminder", Meta: "set today at 12:51", Tone: Warn,
		Title: "Check <the> release",
		Parts: []Part{
			{Text: "Confirm **the build** and read [the notes](https://acme.test/n?a=1&b=2).\n\n- one\n- two <script>"},
			{Quote: "can you <i>confirm</i>?"},
			{Item: &Item{Above: "KAM-52 · Website", Title: "Release 2.4", URL: "https://acme.test/i", Facts: []string{"Review", "High"}}},
			{Group: &Group{Title: "KAM-61", Sub: "Todo", Lines: []Line{{Text: "Dana assigned it to you", At: "13:12"}}}},
			{Numbers: []Number{{"14", "updates"}}},
		},
		Button: Link{"Open reminders", "https://acme.test/reminders"}, Why: "You set this reminder.",
		Links: []Link{{"Manage your reminders", "https://acme.test/reminders"}, {"Bad", "javascript:alert(1)"}}}
	html, text, err := letter.Render()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Acme &lt;b&gt;", "color:#8a5a00", "Check &lt;the&gt; release", "<b>the build</b>", `href="https://acme.test/n?a=1&amp;b=2"`, "<li>two &lt;script&gt;</li>",
		"can you &lt;i&gt;confirm&lt;/i&gt;?", "Release 2.4", ">Review<", "Dana assigned it to you", "13:12", ">14<", `href="https://acme.test/reminders"`, "Acme &lt;b&gt; · acme.test"} {
		if !strings.Contains(html, want) {
			t.Errorf("the HTML misses %q", want)
		}
	}
	if strings.Contains(html, "javascript:alert") || strings.Contains(html, "<script>") {
		t.Errorf("the HTML carries what it must not: %s", html)
	}
	for _, want := range []string{"Reminder · set today at 12:51\nCheck <the> release\n", "> can you <i>confirm</i>?", "KAM-52 · Website\nRelease 2.4\nReview · High\nhttps://acme.test/i",
		"- Dana assigned it to you (13:12)", "Open reminders: https://acme.test/reminders", "--\nYou set this reminder.", "Acme <b> · acme.test"} {
		if !strings.Contains(text, want) {
			t.Errorf("the text misses %q: %s", want, text)
		}
	}
	if html, _, _ := (Letter{Tone: "red;background:url(x)"}).Render(); !strings.Contains(html, "color:"+string(Neutral)) {
		t.Error("an unknown tone is not shown as the neutral one")
	}
}

func TestBothParts(t *testing.T) {
	raw := smtpSender{from: "kam@example.test"}.format(Message{To: "casey@example.test", Subject: "Hi", Text: "Grüße", HTML: "<p>Grüße</p>", FromName: "Acme, Inc."}, time.Now())
	message, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if from, err := mail.ParseAddress(message.Header.Get("From")); err != nil || from.Name != "Acme, Inc." || from.Address != "kam@example.test" {
		t.Fatal("wrong sender", message.Header.Get("From"), err)
	}
	kind, params, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err != nil || kind != "multipart/alternative" {
		t.Fatal(kind, err)
	}
	parts, got := multipart.NewReader(message.Body, params["boundary"]), []string{}
	for {
		part, err := parts.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		// The reader decodes quoted-printable itself, and hides the header when it does.
		body, _ := io.ReadAll(part)
		if part.Header.Get("Content-Transfer-Encoding") != "" {
			body, _ = io.ReadAll(quotedprintable.NewReader(strings.NewReader(string(body))))
		}
		got = append(got, part.Header.Get("Content-Type")+" "+strings.TrimSpace(string(body)))
	}
	if want := "text/plain; charset=utf-8 Grüße|text/html; charset=utf-8 <p>Grüße</p>"; strings.Join(got, "|") != want {
		t.Fatalf("got %q", got)
	}
}
