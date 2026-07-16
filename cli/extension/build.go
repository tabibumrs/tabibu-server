package extension

import (
	"archive/zip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/spf13/cobra"
)

func buildCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "build [path]",
		Short: "Build a .tabibu extension package from source",
		Long: `Build compiles the extension binary for the current platform and packages
it alongside the manifest and optional UI assets into a .tabibu archive.

  tabibu extension build              # build in current directory
  tabibu extension build ./my-ext     # build from a specific directory

The output file is named <name>-<version>.tabibu and is written to the
current working directory.

Set TABIBU_SIGN_KEY to a base64-encoded Ed25519 private key to sign the
manifest. The corresponding public key should be configured in the server's
extensions.registry_public_key setting.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			srcDir := "."
			if len(args) > 0 {
				srcDir = args[0]
			}
			abs, err := filepath.Abs(srcDir)
			if err != nil {
				return fmt.Errorf("resolve path: %w", err)
			}
			return buildPackage(cmd, abs)
		},
	}
}

func buildPackage(cmd *cobra.Command, srcDir string) error {
	manifestPath := filepath.Join(srcDir, "manifest.toml")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest.toml: %w", err)
	}

	var mf buildManifest
	if _, err := toml.Decode(string(data), &mf); err != nil {
		return fmt.Errorf("parse manifest.toml: %w", err)
	}

	name := mf.Extension.Name
	version := mf.Extension.Version
	if name == "" || version == "" {
		return fmt.Errorf("manifest.toml must have extension.name and extension.version")
	}
	binaryRelPath := mf.Runtime.Binary
	if binaryRelPath == "" {
		binaryRelPath = "bin/" + name
	}

	// Compile the binary for the current platform.
	goos := runtime.GOOS
	goarch := runtime.GOARCH
	platformBin := name + "-" + goos + "-" + goarch
	if goos == "windows" {
		platformBin += ".exe"
	}
	binDir := filepath.Join(srcDir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return fmt.Errorf("create bin/: %w", err)
	}
	outBin := filepath.Join(binDir, platformBin)
	fmt.Fprintf(cmd.OutOrStdout(), "Building %s/%s binary…\n", goos, goarch)
	buildCmd := exec.Command("go", "build", "-o", outBin, ".")
	buildCmd.Dir = srcDir
	buildCmd.Stdout = os.Stdout
	buildCmd.Stderr = os.Stderr
	buildCmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)
	if err := buildCmd.Run(); err != nil {
		return fmt.Errorf("go build: %w", err)
	}

	// Collect all file entries that will go into the archive.
	type fileEntry struct {
		srcPath  string
		archPath string
	}
	entries := []fileEntry{
		{srcPath: manifestPath, archPath: "manifest.toml"},
		{srcPath: outBin, archPath: "bin/" + platformBin},
	}
	uiDist := filepath.Join(srcDir, "ui", "dist")
	if _, err := os.Stat(uiDist); err == nil {
		if err := filepath.Walk(uiDist, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return err
			}
			rel, err := filepath.Rel(uiDist, path)
			if err != nil {
				return err
			}
			entries = append(entries, fileEntry{
				srcPath:  path,
				archPath: "ui/dist/" + strings.ReplaceAll(rel, string(filepath.Separator), "/"),
			})
			return nil
		}); err != nil {
			return fmt.Errorf("walk ui/dist: %w", err)
		}
	}

	// Hash every file to build SHA256SUMS.
	var sumsBuilder strings.Builder
	for _, e := range entries {
		h, err := hashFile(e.srcPath)
		if err != nil {
			return fmt.Errorf("hash %s: %w", e.srcPath, err)
		}
		fmt.Fprintf(&sumsBuilder, "%x  %s\n", h, e.archPath)
	}
	sumsBytes := []byte(sumsBuilder.String())

	// Optionally sign SHA256SUMS (not the manifest — the sums file covers everything).
	var sigBytes []byte
	if keyB64 := os.Getenv("TABIBU_SIGN_KEY"); keyB64 != "" {
		raw, err := base64.StdEncoding.DecodeString(keyB64)
		if err != nil {
			return fmt.Errorf("decode TABIBU_SIGN_KEY: %w", err)
		}
		key := ed25519.PrivateKey(raw)
		hash := sha256.Sum256(sumsBytes)
		sig := ed25519.Sign(key, hash[:])
		sigBytes = []byte(base64.StdEncoding.EncodeToString(sig))
	}

	// Assemble the .tabibu zip: SHA256SUMS and signature first, then content.
	outName := name + "-" + version + ".tabibu"
	outFile, err := os.Create(outName)
	if err != nil {
		return fmt.Errorf("create %s: %w", outName, err)
	}
	defer outFile.Close()

	zw := zip.NewWriter(outFile)
	defer zw.Close()

	w, err := zw.Create("SHA256SUMS")
	if err != nil {
		return err
	}
	if _, err := w.Write(sumsBytes); err != nil {
		return err
	}

	if len(sigBytes) > 0 {
		w, err := zw.Create("signature.sig")
		if err != nil {
			return err
		}
		if _, err := w.Write(sigBytes); err != nil {
			return err
		}
	}

	for _, e := range entries {
		if err := addFileToZip(zw, e.srcPath, e.archPath); err != nil {
			return err
		}
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Built %s\n", outName)
	return nil
}

// hashFile computes the SHA-256 hash of a file by streaming it — avoids loading
// the entire binary into RAM.
func hashFile(path string) ([32]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return [32]byte{}, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return [32]byte{}, err
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum, nil
}

func addFileToZip(zw *zip.Writer, src, dest string) error {
	f, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open %s: %w", src, err)
	}
	defer f.Close()
	w, err := zw.Create(dest)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}

func addDirToZip(zw *zip.Writer, srcDir, destPrefix string) error {
	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		dest := destPrefix + "/" + strings.ReplaceAll(rel, string(filepath.Separator), "/")
		return addFileToZip(zw, path, dest)
	})
}

// buildManifest is the subset of manifest.toml needed by the build command.
type buildManifest struct {
	Extension struct {
		Name    string `toml:"name"`
		Version string `toml:"version"`
	} `toml:"extension"`
	Runtime struct {
		Binary string `toml:"binary"`
	} `toml:"runtime"`
}
