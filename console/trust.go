package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// trustedKey is the base64 ed25519 public key of the team. Set at build time:
//
//	-ldflags "-X main.trustedKey=BASE64"
//
// With a key, the console runs only scripts listed in a manifest signed by that key.
var trustedKey = ""

const (
	manifestFile  = "manifest.json"
	signatureFile = "manifest.sig"
)

type Manifest struct {
	Version int               `json:"version"`
	Created string            `json:"created"`
	Signer  string            `json:"signer,omitempty"`
	Files   map[string]string `json:"files"` // path -> sha256 hex
}

type trustState int

const (
	trustNone   trustState = iota // no manifest at all
	trustHashes                   // manifest present, signature not checked (no key built in)
	trustSigned                   // manifest signed by the trusted key
)

func (t trustState) label() string {
	switch t {
	case trustSigned:
		return paint(cGreen, "signed ✓")
	case trustHashes:
		return paint(cYellow, "hashes only, no signing key built in")
	}
	return paint(cRed, "unsigned")
}

// verifiedSource checks every file it returns against the manifest.
type verifiedSource struct {
	inner    Source
	paths    []string // listed once, after the GitHub ref is pinned to a commit
	manifest *Manifest
	state    trustState
	strict   bool // a trusted key is built in: refuse anything not signed
}

func sha(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func publicKey() (ed25519.PublicKey, error) {
	// A key built into the binary cannot be overridden from the environment.
	k := strings.TrimSpace(trustedKey)
	if k == "" {
		k = strings.TrimSpace(os.Getenv("AIRDROPSIONODES_TRUSTED_KEY"))
	}
	if k == "" {
		return nil, nil
	}
	raw, err := base64.StdEncoding.DecodeString(k)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New("built-in trusted key is malformed")
	}
	return ed25519.PublicKey(raw), nil
}

func newVerifiedSource(inner Source) (*verifiedSource, error) {
	v := &verifiedSource{inner: inner}
	pub, err := publicKey()
	if err != nil {
		return nil, err
	}
	v.strict = pub != nil
	if v.paths, err = inner.Paths(); err != nil { // pins the commit first
		return nil, err
	}

	mraw, merr := inner.Read(manifestFile)
	if merr != nil {
		if v.strict {
			return nil, fmt.Errorf("no %s in the repo, and this console only runs signed scripts", manifestFile)
		}
		return v, nil // trustNone
	}
	var m Manifest
	if err := json.Unmarshal(mraw, &m); err != nil {
		return nil, fmt.Errorf("%s is broken: %v", manifestFile, err)
	}
	v.manifest, v.state = &m, trustHashes
	if pub != nil {
		sraw, err := inner.Read(signatureFile)
		if err != nil {
			return nil, fmt.Errorf("%s is missing", signatureFile)
		}
		sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sraw)))
		if err != nil || !ed25519.Verify(pub, mraw, sig) {
			return nil, errors.New("manifest signature is INVALID. Someone changed the scripts without the team key")
		}
		v.state = trustSigned
	}
	return v, nil
}

func (v *verifiedSource) Describe() string         { return v.inner.Describe() }
func (v *verifiedSource) Paths() ([]string, error) { return v.paths, nil }

func (v *verifiedSource) Read(path string) ([]byte, error) {
	b, err := v.inner.Read(path)
	if err != nil || v.manifest == nil {
		return b, err
	}
	want, listed := v.manifest.Files[path]
	if !listed {
		if v.strict {
			return nil, fmt.Errorf("%s is not in the signed manifest", path)
		}
		return b, nil
	}
	if got := sha(b); got != want {
		return nil, fmt.Errorf("%s does not match the manifest (sha256 %s…, expected %s…)", path, got[:12], want[:12])
	}
	return b, nil
}

// ---------- team tools: keygen / sign / verify ----------

func cmdKeygen(out string) error {
	if out == "" {
		out = "airdropsionodes-signing.key"
	}
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("%s already exists, not overwriting", out)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, []byte(base64.StdEncoding.EncodeToString(priv)+"\n"), 0o600); err != nil {
		return err
	}
	ok("Private key written to %s (keep it offline, never commit it)", out)
	fmt.Println("Public key, build it into the console with ./build.sh owner/repo main <this key>:")
	fmt.Println(base64.StdEncoding.EncodeToString(pub))
	return nil
}

func signable(dir string) ([]string, error) {
	var files []string
	err := filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if fi.IsDir() {
			if strings.HasPrefix(fi.Name(), ".") && p != dir {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if rel == manifestFile || rel == signatureFile {
			return nil
		}
		if strings.HasSuffix(rel, ".sh") || strings.HasSuffix(rel, ".json") {
			files = append(files, rel)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func cmdSign(dir, keyFile string) error {
	if dir == "" {
		return errors.New("usage: airdropsionodes sign <scripts-dir> [key-file]")
	}
	if keyFile == "" {
		keyFile = "airdropsionodes-signing.key"
	}
	kraw, err := os.ReadFile(keyFile)
	if err != nil {
		return err
	}
	priv, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(kraw)))
	if err != nil || len(priv) != ed25519.PrivateKeySize {
		return errors.New("key file is not an airdropsionodes signing key")
	}
	files, err := signable(dir)
	if err != nil {
		return err
	}
	m := Manifest{Version: 1, Created: time.Now().UTC().Format(time.RFC3339), Files: map[string]string{}}
	host, _ := os.Hostname()
	m.Signer = os.Getenv("USER") + "@" + host
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil {
			return err
		}
		if strings.HasSuffix(f, ".sh") {
			if _, err := prepareScript(b); err != nil {
				return fmt.Errorf("%s fails the safety check: %v", f, err)
			}
		}
		m.Files[f] = sha(b)
	}
	mraw, _ := json.MarshalIndent(m, "", "  ")
	mraw = append(mraw, '\n')
	sig := ed25519.Sign(ed25519.PrivateKey(priv), mraw)
	if err := os.WriteFile(filepath.Join(dir, manifestFile), mraw, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, signatureFile), []byte(base64.StdEncoding.EncodeToString(sig)+"\n"), 0o644); err != nil {
		return err
	}
	ok("Signed %d files. Commit %s and %s together with the scripts.", len(files), manifestFile, signatureFile)
	return nil
}

func cmdVerify(dir string) error {
	if dir == "" {
		return errors.New("usage: airdropsionodes verify <scripts-dir>")
	}
	v, err := newVerifiedSource(localSource{root: dir})
	if err != nil {
		return err
	}
	if v.manifest == nil {
		return errors.New("no manifest.json, run airdropsionodes sign first")
	}
	files, _ := signable(dir)
	bad := 0
	for _, f := range files {
		if _, err := v.Read(f); err != nil {
			fail("%v", err)
			bad++
		} else if _, listed := v.manifest.Files[f]; !listed {
			warn("%s is not signed", f)
			bad++
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d problem(s)", bad)
	}
	ok("%d files match the manifest, %s", len(files), v.state.label())
	return nil
}
