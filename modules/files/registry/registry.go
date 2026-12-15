// Package registry is the files module's resource registry — kept in its
// own package (no DB access, no module imports) so any module can declare
// its file-carrying tables (which kinds, how many of each, which content
// types, which privileges gate them) without importing the files module.
package registry

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"

	"gorm.io/gorm"
)

// Cardinality says how many live files of a kind one resource may hold.
type Cardinality int

const (
	// One — a re-upload replaces (voids) the previous file (avatar, logo).
	One Cardinality = iota
	// Many — each upload is appended (gallery, documents).
	Many
)

// Accept says which content types a kind takes.
type Accept int

const (
	// Images — jpeg/png/webp/gif/heic only.
	Images Accept = iota
	// Documents — images plus PDF, plain text/CSV and office documents.
	Documents
)

// KindSpec declares one kind a resource accepts.
type KindSpec struct {
	Cardinality Cardinality
	Accept      Accept
}

// Kinds the built-in modules use. Application-defined text in the DB, so a
// new kind needs no migration.
const (
	KindAvatar     = "avatar"
	KindGallery    = "gallery"
	KindDocument   = "document"
	KindAttachment = "attachment"
	KindLogo       = "logo"
)

// ContentURL is the stable route a file's bytes are served from.
func ContentURL(id string) string { return "/v1/files/" + id + "/content" }

// Common specs, so registrations read as one line each.
var (
	SingleImage = KindSpec{Cardinality: One, Accept: Images}
	ImageSet    = KindSpec{Cardinality: Many, Accept: Images}
	DocumentSet = KindSpec{Cardinality: Many, Accept: Documents}
)

// SingleSetHook runs inside the upload transaction after a One-kind file
// replaces its predecessor — e.g. persons mirrors the avatar URL into
// persons.photo_url so every existing photo_url reader keeps working.
// url is "" when the file was removed.
type SingleSetHook func(ctx context.Context, tx *gorm.DB, resourceID, kind, url string) error

// Resource declares one table whose rows can carry files.
type Resource struct {
	// Read/Write privileges gating list/view and upload/edit/delete; ""
	// means any signed-in user.
	Read  string
	Write string
	// ReadAlso lists further privileges that each grant read on their own —
	// e.g. a patient's photo is readable by anyone who may see the patient,
	// not only by holders of persons:read.
	ReadAlso []string
	Kinds    map[string]KindSpec
	// OnSingleSet is optional; see SingleSetHook.
	OnSingleSet SingleSetHook
}

var (
	mu       sync.RWMutex
	registry = map[string]Resource{}
)

// Register declares that rows of table can carry files. Called from each
// owning module's constructor. Panics on a duplicate — a programming error.
func Register(table string, r Resource) {
	mu.Lock()
	defer mu.Unlock()
	if _, dup := registry[table]; dup {
		panic(fmt.Sprintf("files: resource %q registered twice", table))
	}
	if len(r.Kinds) == 0 {
		r.Kinds = map[string]KindSpec{KindGallery: ImageSet}
	}
	registry[table] = r
}

// Lookup returns the registration for table.
func Lookup(table string) (Resource, bool) {
	mu.RLock()
	defer mu.RUnlock()
	r, ok := registry[table]
	return r, ok
}

// KindInfo describes one kind for discovery.
type KindInfo struct {
	Multiple bool   `json:"multiple"`
	Accept   string `json:"accept"` // "images" | "documents"
}

// Info describes one registered resource, for discovery (GET /files/resources).
type Info struct {
	Table string              `json:"table"`
	Kinds map[string]KindInfo `json:"kinds"`
}

// Registered lists every registered resource, sorted by table.
func Registered() []Info {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Info, 0, len(registry))
	for table, r := range registry {
		kinds := map[string]KindInfo{}
		for k, spec := range r.Kinds {
			accept := "images"
			if spec.Accept == Documents {
				accept = "documents"
			}
			kinds[k] = KindInfo{Multiple: spec.Cardinality == Many, Accept: accept}
		}
		out = append(out, Info{Table: table, Kinds: kinds})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Table < out[j].Table })
	return out
}

// imageTypes → extension. Sniffed with http.DetectContentType except HEIC,
// which it doesn't recognise (the declared type is trusted for that one).
var imageTypes = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/webp": "webp",
	"image/gif":  "gif",
	"image/heic": "heic",
	"image/heif": "heif",
}

// documentTypes are accepted on top of imageTypes for Documents kinds.
// Office formats sniff as application/zip or octet-stream, so for those the
// declared type is trusted once sniffing agrees it's a container.
var documentTypes = map[string]string{
	"application/pdf":    "pdf",
	"text/plain":         "txt",
	"text/csv":           "csv",
	"application/msword": "doc",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": "docx",
	"application/vnd.ms-excel": "xls",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": "xlsx",
}

// IsImage reports whether contentType is one of the accepted image types.
func IsImage(contentType string) bool {
	_, ok := imageTypes[contentType]
	return ok
}

// ResolveType decides an upload's stored content type and extension from
// its bytes (and, only where sniffing can't be decisive, the client's
// declared type). ok is false when accept doesn't take this file.
func ResolveType(data []byte, declared string, accept Accept) (contentType, ext string, ok bool) {
	sniffed := strings.Split(http.DetectContentType(data), ";")[0]
	declared = strings.ToLower(strings.TrimSpace(strings.Split(declared, ";")[0]))
	if ext, ok := imageTypes[sniffed]; ok {
		return sniffed, ext, true
	}
	if declared == "image/heic" || declared == "image/heif" {
		return declared, imageTypes[declared], true
	}
	if accept != Documents {
		return "", "", false
	}
	if ext, ok := documentTypes[sniffed]; ok {
		// text/plain sniffs for CSV too — keep the more specific declared one.
		if sniffed == "text/plain" && declared == "text/csv" {
			return declared, documentTypes[declared], true
		}
		return sniffed, ext, true
	}
	if ext, ok := documentTypes[declared]; ok &&
		(sniffed == "application/zip" || sniffed == "application/octet-stream") {
		return declared, ext, true
	}
	return "", "", false
}

// DefaultKind is the kind an upload gets when none is named.
func (r Resource) DefaultKind() string {
	for _, k := range []string{KindGallery, KindDocument, KindAttachment} {
		if _, ok := r.Kinds[k]; ok {
			return k
		}
	}
	for k := range r.Kinds {
		return k
	}
	return KindGallery
}
