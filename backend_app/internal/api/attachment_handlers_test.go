package api

import (
	"testing"

	"familytree/backend/internal/db"
)

func TestEscapeFilename(t *testing.T) {
	if escapeFilename(`say "hi"`) != `say 'hi'` {
		t.Fatal(escapeFilename(`say "hi"`))
	}
}

func TestAttachmentFileURL(t *testing.T) {
	if attachmentFileURL("t1", "a1") != "/api/trees/t1/attachments/a1/file" {
		t.Fatal(attachmentFileURL("t1", "a1"))
	}
}

func TestToAttachmentJSON(t *testing.T) {
	a := db.Attachment{
		ID: "aid", PersonID: "pid", OriginalName: "f.txt", MimeType: "text/plain",
		Description: "d", CreatedAt: "now",
	}
	j := toAttachmentJSON("tree1", a)
	if j.URL != "/api/trees/tree1/attachments/aid/file" {
		t.Fatal(j.URL)
	}
}
