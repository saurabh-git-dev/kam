package database

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	pilotpoint "kam/internal/contracts/points/pilot"
)

// withoutReads makes every model one that reads text only, until the function it returns is called.
func withoutReads(t *testing.T, s suggestionTest) (restore func()) {
	t.Helper()
	var reads string
	if err := s.db.QueryRow(t.Context(), "SELECT json_object_agg(id,reads)::text FROM ai_models WHERE reads IS NOT NULL").Scan(&reads); err != nil {
		t.Fatal(err)
	}
	s.exec("UPDATE ai_models SET reads=NULL")
	return func() {
		s.exec("UPDATE ai_models m SET reads=j.value FROM jsonb_each($1::jsonb) j WHERE m.id=j.key::uuid", reads)
	}
}

// testFetchedAhead checks which files of a message are fetched before anything asks for them: what any model that is
// turned on can be shown, whichever answers.
func testFetchedAhead(t *testing.T, s suggestionTest, place *placeFiles, script func(...string), last func() string,
	ask func(string, ...pilotpoint.File) pilotpoint.Post, idOf func(text, name string) string, until func(string, func() bool)) {
	ofSession := func(id string) bool {
		return s.number("SELECT count(*) FROM pilot_session_files p JOIN files f ON f.id=p.id WHERE p.id=$1::uuid", id) == 1
	}
	picture := "\x89PNG\r\n\x1a\n" + strings.Repeat("q", 40)
	place.set("dark", placeFile{content: strings.NewReader(picture)})
	place.set("words", placeFile{content: strings.NewReader("only words")})
	restore := withoutReads(t, s)
	script(scripted("end_turn", block{"text", "Got them.", ""}))
	ask("for a model of words", pilotpoint.File{Key: "dark", Name: "dark.png", MediaType: "image/png", Size: 48}, pilotpoint.File{Key: "words", Name: "words.txt", MediaType: "text/plain", Size: 10})
	until("the text is stored", func() bool { return ofSession(idOf("for a model of words", "words.txt")) })
	script(scripted("tool_use", block{"tool", "read_file", `{"id":"` + idOf("for a model of words", "dark.png") + `"}`}), scripted("end_turn", block{"text", "No.", ""}))
	ask("look at the dark one")
	s.check(last(), true, "dark.png · image/png · 48 bytes · can be attached, but not read: this model can't read this type of file", "This model can read text files of up to 1 MB.")
	if place.askedFor("dark") != 0 {
		t.Fatal("a picture was fetched though no model can be shown one")
	}
	restore()

	// The list of an earlier message says what the model that answers now can do, and read_file fetches the file.
	script(scripted("tool_use", block{"tool", "read_file", `{"id":"` + idOf("for a model of words", "dark.png") + `"}`}), scripted("end_turn", block{"text", "Yes.", ""}))
	ask("look again")
	s.check(last(), true, "dark.png · image/png · 48 bytes · read_file shows it", `"media_type":"image/png"`)
	if !ofSession(idOf("for a model of words", "dark.png")) {
		t.Fatal("the picture is not a file of the session")
	}

	// A model that is turned on and does not answer decides too, and a PDF that is too long to be shown is fetched.
	s.call("owner", "POST", "/integrations/ai/registry/anthropic", `{"model":"reads-office","inputPrice":1,"outputPrice":2,"enabled":true,"reads":[{"types":["application/vnd.openxmlformats-officedocument.wordprocessingml.document"]}]}`, 201)
	defer s.exec("DELETE FROM ai_models WHERE model='reads-office'")
	var office bytes.Buffer
	archive := zip.NewWriter(&office)
	if _, err := archive.Create("[Content_Types].xml"); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	place.set("plan", placeFile{content: &office})
	place.set("long", placeFile{content: strings.NewReader("%PDF-1.4 /Type /Page ")})
	script(scripted("end_turn", block{"text", "Got them.", ""}))
	ask("a plan", pilotpoint.File{Key: "plan", Name: "plan.docx", MediaType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Size: 900},
		pilotpoint.File{Key: "long", Name: "long.pdf", MediaType: "application/pdf", Size: 9_000_000}, pilotpoint.File{Key: "huge", Name: "huge.pdf", MediaType: "application/pdf", Size: 20_000_001})
	s.check(last(), true, "can be attached, but not read: larger than can be read here (2 MB at most)")
	until("the plan and the PDF are stored", func() bool { return ofSession(idOf("a plan", "plan.docx")) && ofSession(idOf("a plan", "long.pdf")) })
	if place.askedFor("huge") != 0 {
		t.Fatal("a file of more than 20 MB was fetched before anything asked for it")
	}
}

// testShownFiles checks that one answer never holds more files than fit, however many lookups the team allows, and that
// it goes on.
func testShownFiles(t *testing.T, s suggestionTest, script func(...string), sent func() []string) {
	s.exec("UPDATE pilot_settings SET answer_lookups=100")
	defer s.exec("UPDATE pilot_settings SET answer_lookups=15")
	var made, added struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("owner", "POST", "/pilot/sessions", `{}`, 201)), &made); err != nil {
		t.Fatal(err)
	}
	chat := "/pilot/sessions/" + made.ID
	if err := json.Unmarshal([]byte(s.call("owner", "POST", chat+"/files?name=shot.png", "\x89PNG\r\n\x1a\n"+strings.Repeat("q", 40), 201)), &added); err != nil {
		t.Fatal(err)
	}
	read := block{"tool", "read_file", `{"id":"` + added.ID + `"}`}
	var many []block
	for range 21 {
		many = append(many, read)
	}
	before := len(sent())
	script(scripted("tool_use", many...), scripted("tool_use", read), scripted("end_turn", block{"text", "Seen.", ""}))
	s.call("owner", "POST", chat+"/messages", `{"text":"Look at all of them","files":["`+added.ID+`"]}`, 200)
	prompts := sent()[before:]
	if len(prompts) != 3 {
		t.Fatalf("%d requests", len(prompts))
	}
	for i, want := range []int{0, 20, 1} {
		if got := strings.Count(prompts[i], `"media_type":"image/png"`); got != want {
			t.Errorf("request %d shows %d files, want %d", i+1, got, want)
		}
	}
	s.check(prompts[1], true, "as many as can be shown at once (20 files and 15 MB)")
	s.check(prompts[2], true, "[Shortened to save room")
}
