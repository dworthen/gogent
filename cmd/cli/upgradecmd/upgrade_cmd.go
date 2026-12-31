package upgradecmd

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"runtime"
	"strings"

	"github.com/dworthen/cligo"
)

var (
	Version = "0.2.0"
	repo    = "dworthen/gogent"
	binName = "gogent"
	osMap   = map[string]string{
		"windows": "win",
		"darwin":  "darwin",
		"linux":   "linux",
	}
	archMap = map[string]string{
		"amd64": "x64",
		"arm64": "arm64",
	}
)

type release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"assets"`
}

func (r release) isUpdateAvailable() (bool, string) {
	if r.TagName != "v"+Version {
		return true, r.TagName
	}
	return false, ""
}

func (r release) download() error {
	archiveName, err := getArchiveName()
	if err != nil {
		return err
	}

	var assetURL string
	for _, asset := range r.Assets {
		if asset.Name == archiveName {
			assetURL = asset.URL
			break
		}
	}
	if assetURL == "" {
		return fmt.Errorf("asset not found: %s", archiveName)
	}

	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	fmt.Printf("Downloading %s archive\n", archiveName)
	resp, err := fetchUrl(assetURL, true)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	fmt.Printf("Extracting archive %s to %s\n", archiveName, exePath)
	if strings.HasSuffix(archiveName, ".tar.gz") {
		return extractTarGz(resp.Body, exePath)
	} else if strings.HasSuffix(archiveName, ".zip") {
		return extractZip(resp.Body, exePath)
	}
	return fmt.Errorf("unsupported archive format: %s", archiveName)
}

func extractTarGz(r io.Reader, dest string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return fmt.Errorf("%s not found in archive", binName)
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg && path.Base(h.Name) == binName {
			return writeBinary(tr, dest)
		}
	}
}

func extractZip(r io.Reader, dest string) error {
	data, err := io.ReadAll(r) // zip needs random access
	if err != nil {
		return err
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		if !f.FileInfo().IsDir() && path.Base(f.Name) == binName+".exe" {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			return writeBinary(rc, dest)
		}
	}
	return fmt.Errorf("%s not found in archive", binName)
}

func writeBinary(r io.Reader, exePath string) error {

	if err := renameBinary(exePath); err != nil {
		return err
	}

	f, err := os.OpenFile(exePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		restoreErr := restoreBinary(exePath)
		if restoreErr != nil {
			return restoreErr
		}
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		restoreErr := restoreBinary(exePath)
		if restoreErr != nil {
			return restoreErr
		}
		closeErr := f.Close()
		if closeErr != nil {
			return closeErr
		}
		return err
	}
	if !strings.HasSuffix(exePath, ".exe") {
		if err := removeBinary(exePath); err != nil {
			return err
		}
	}
	fmt.Printf("Successfully downloaded and extracted archive to %s\n", exePath)
	return f.Close()
}

func getOS() (string, error) {
	osName, ok := osMap[runtime.GOOS]
	if !ok {
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
	return osName, nil
}

func getArch() (string, error) {
	arch, ok := archMap[runtime.GOARCH]
	if !ok {
		return "", fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
	}
	return arch, nil
}

func getArchiveName() (string, error) {
	osName, err := getOS()
	if err != nil {
		return "", err
	}
	arch, err := getArch()
	if err != nil {
		return "", err
	}
	ext := "tar.gz"
	if osName == "win" {
		ext = "zip"
	}
	return fmt.Sprintf("%s-%s.%s", osName, arch, ext), nil
}

func fetchUrl(url string, stream bool) (*http.Response, error) {
	req, _ := http.NewRequest("GET", url, nil)
	if stream {
		req.Header.Set("Accept", "application/octet-stream")
	} else {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	if t := os.Getenv("GITHUB_TOKEN"); t != "" { // optional; avoids rate limits
		req.Header.Set("Authorization", "Bearer "+t)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp, nil
}

func getReleaseInfo() (*release, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
	resp, err := fetchUrl(url, false)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var rel release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

func renameBinary(exePath string) error {
	renamed := exePath + ".old"

	if err := removeBinary(exePath); err != nil {
		return err
	}

	return os.Rename(exePath, renamed)
}

func restoreBinary(exePath string) error {
	backupPath := exePath + ".old"
	if _, err := os.Stat(backupPath); err == nil {
		return os.Rename(backupPath, exePath)
	} else {
		return fmt.Errorf("failed to restore %s: %w", exePath, err)
	}
}

func removeBinary(exePath string) error {
	exePath = exePath + ".old"
	if _, err := os.Stat(exePath); err == nil {
		return os.Remove(exePath)
	} else if os.IsNotExist(err) {
		return nil
	} else {
		return err
	}
}

type flags struct {
	Check bool `cligo:"short=c,description=Check for updates before upgrading"`
}

func runUpgradeCmd(args []string, flags flags) error {
	rel, err := getReleaseInfo()
	if err != nil {
		return err
	}
	isNewer, tag := rel.isUpdateAvailable()
	if !isNewer {
		fmt.Printf("You are already using the latest version, %s.\n", Version)
		return nil
	}
	if flags.Check {
		fmt.Printf("New version available. Current version: %s, New version: %s\n", Version, tag)
		return nil
	}

	err = rel.download()
	if err != nil {
		return err
	}

	return nil
}

func UpgradeCmd() cligo.Runnable {
	upgradeCmd := cligo.MustNewCommand(
		cligo.WithName[flags]("upgrade"),
		cligo.WithDescription[flags]("Upgrade the application."),
		cligo.WithRun(runUpgradeCmd),
	)
	return upgradeCmd
}
