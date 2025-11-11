package controller

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"maas-go/internal/otp-builder-agent/config"
	"maas-go/internal/otp/model"
	"maas-go/pkg/logger"

	"github.com/minio/minio-go/v7"
)

type OtpBuilderController struct {
	logger      logger.Logger
	minioClient *minio.Client

	mu         sync.Mutex
	cancel     context.CancelFunc
	running    bool
	currentCmd *exec.Cmd
}

var ErrBuildStopped = errors.New("transit graph build failed: build was stopped by user")

func NewOtpBuilderController(logger logger.Logger, minioClient *minio.Client) *OtpBuilderController {
	return &OtpBuilderController{
		logger:      logger,
		minioClient: minioClient,
	}
}

func (o *OtpBuilderController) DownloadZip(url string) (string, error) {
	// ensure working dir exists
	if err := os.MkdirAll(config.FullWorkingDir(), os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create working dir: %w", err)
	}

	// take filename from URL
	fileName := filepath.Base(url)
	// if URL has query string, strip it
	if strings.Contains(fileName, "?") {
		fileName = strings.SplitN(fileName, "?", 2)[0]
	}
	outPath := filepath.Join(config.FullWorkingDir(), fileName)

	o.logger.Infof("Starting download from %s to %s", url, outPath)

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("failed to download, HTTP status: %s", resp.Status)
	}

	outFile, err := os.Create(outPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, resp.Body); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	o.logger.Infof("Downloaded file successfully: %s", outPath)
	return outPath, nil
}

func (o *OtpBuilderController) ExtractZip(zipPath string) (string, error) {
	tempDir := filepath.Join(config.FullWorkingDir(), "netex_extract")
	o.logger.Infof("Extracting zip %s to %s", zipPath, tempDir)

	if err := os.MkdirAll(tempDir, os.ModePerm); err != nil {
		return "", err
	}

	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer r.Close()

	for _, f := range r.File {
		o.logger.Infof("Found in ZIP: %s", f.Name)
		outPath := filepath.Join(tempDir, f.Name)

		if f.FileInfo().IsDir() {
			os.MkdirAll(outPath, os.ModePerm)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(outPath), os.ModePerm); err != nil {
			return "", err
		}

		rc, err := f.Open()
		if err != nil {
			return "", err
		}

		outFile, err := os.Create(outPath)
		if err != nil {
			rc.Close()
			return "", err
		}

		if _, err := io.Copy(outFile, rc); err != nil {
			rc.Close()
			outFile.Close()
			return "", err
		}

		rc.Close()
		outFile.Close()
	}

	o.logger.Infof("Extraction completed: %s", tempDir)
	return tempDir, nil
}

func (o *OtpBuilderController) WriteBuildConfig(feeds []model.TransitFeed, sources []string) error {
	configPath := filepath.Join(config.FullWorkingDir(), "build-config.json")

	cfg := map[string]interface{}{
		"transitServiceStart":    "-P12M",
		"transitServiceEnd":      "P64M",
		"platformEntriesLinking": true,
		"subwayAccessTime":       0,
		"dataImportReport":       true,
		"areaVisibility":         true,
		"netexDefaults": map[string]string{
			"groupFilePattern": "(.*)\\.xml",
		},
		"osmDefaults": map[string]string{
			"osmTagMapping": "default",
		},
		"transitFeeds": []map[string]interface{}{},
		"osm": []map[string]string{
			{"source": "campania.osm.pbf"},
		},
	}

	for i, f := range feeds {
		cfg["transitFeeds"] = append(cfg["transitFeeds"].([]map[string]interface{}), map[string]interface{}{
			"type":   strings.ToLower(f.Type),
			"feedId": f.FeedId,
			"source": sources[i],
		})
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal build config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write build config: %w", err)
	}

	o.logger.Infof("Wrote build config: %s", configPath)
	return nil
}

func (o *OtpBuilderController) RunFullBuild(buildMsg *BuildMessage) (string, error) {
	o.mu.Lock()
	if o.running {
		o.mu.Unlock()
		return "", errors.New("another build is already running")
	}

	o.cleanupOldBuildFiles()

	ctx, cancel := context.WithCancel(context.Background())
	o.cancel = cancel
	o.running = true
	o.mu.Unlock()

	defer func() {
		o.mu.Lock()
		o.running = false
		o.cancel = nil
		o.mu.Unlock()
	}()

	o.logger.Infof("Starting full OTP build pipeline for BuildID=%d, Tenant=%s", buildMsg.Build.ID, buildMsg.Tenant)
	var fullLog string
	var feedSources []string

	for _, feed := range buildMsg.Build.TransitFeeds {
		select {
		case <-ctx.Done():
			return fullLog, ErrBuildStopped
		default:
		}

		// Download feed
		zipPath, err := o.DownloadZip(feed.SnapshotURL)
		if err != nil {
			msg := fmt.Sprintf("Download failed for feed %s", feed.FeedId)
			o.logger.Error(fmt.Sprintf("%s: %v", msg, err))
			fullLog += msg + ": " + err.Error() + "\n"
			return fullLog, fmt.Errorf("%s: %w", msg, err)
		}

		// Extract feed
		extractedDir, err := o.ExtractZip(zipPath)
		if err != nil {
			msg := fmt.Sprintf("Extraction failed for feed %s: %v", feed.FeedId, err)
			o.logger.Error(msg)
			fullLog += msg + "\n"
			return fullLog, errors.New(msg)
		}
		o.logger.Infof("Feed %s extracted into %s", feed.FeedId, extractedDir)
		feedSources = append(feedSources, filepath.Base(feed.SnapshotURL))
	}

	// Write build config
	if err := o.WriteBuildConfig(buildMsg.Build.TransitFeeds, feedSources); err != nil {
		msg := fmt.Sprintf("Write build config failed: %v", err)
		o.logger.Error(msg)
		fullLog += msg + "\n"
		return fullLog, errors.New(msg)
	}

	// Build street graph
	if config.AppConfig.Otp.BuildStreet {
		streetLog, err := o.runCommandWithContext(ctx, "--buildStreet")
		fullLog += streetLog + "\n"
		if err != nil {
			if errors.Is(err, ErrBuildStopped) {
				return fullLog, ErrBuildStopped
			}
			msg := fmt.Sprintf("Street graph build failed: %v", err)
			o.logger.Error(msg)
			fullLog += msg + "\n"
			return fullLog, errors.New(msg)
		}
	}

	// Build transit graph
	transitLog, err := o.runCommandWithContext(ctx, "--loadStreet")
	fullLog += transitLog + "\n"
	if err != nil {
		if errors.Is(err, ErrBuildStopped) {
			return fullLog, ErrBuildStopped
		}
		msg := fmt.Sprintf("Transit graph build failed: %v", err)
		o.logger.Error(msg)
		fullLog += msg + "\n"
		return fullLog, errors.New(msg)
	}

	// Upload graph.obj to MinIO
	graphPath := filepath.Join(config.FullWorkingDir(), "graph.obj")
	if _, err := os.Stat(graphPath); err == nil {
		objectName := fmt.Sprintf("builds/%d_%s/graph.obj", buildMsg.Build.ID, buildMsg.Build.Name)
		bucketName := buildMsg.Tenant

		// Ensure bucket exists
		exists, err := o.minioClient.BucketExists(context.Background(), bucketName)
		if err != nil {
			o.logger.Errorf("Failed to check bucket: %v", err)
		}
		if !exists {
			if err := o.minioClient.MakeBucket(context.Background(), bucketName, minio.MakeBucketOptions{}); err != nil {
				o.logger.Errorf("Failed to create bucket %s: %v", bucketName, err)
			}
		}

		// Upload new object
		_, err = o.minioClient.FPutObject(
			context.Background(),
			bucketName,
			objectName,
			graphPath,
			minio.PutObjectOptions{},
		)
		if err != nil {
			o.logger.Errorf("Failed to upload graph.obj to MinIO: %v", err)
		} else {
			o.logger.Infof("Uploaded new graph.obj to bucket %s/%s", bucketName, objectName)
		}
	} else {
		o.logger.Warnf("graph.obj not found, skipping upload")
	}

	o.logger.Infof("OTP full build pipeline completed successfully for BuildID=%d", buildMsg.Build.ID)
	return fullLog, nil
}

func (o *OtpBuilderController) runCommandWithContext(ctx context.Context, arg string) (string, error) {
	var stdout, stderr bytes.Buffer
	var cmd *exec.Cmd

	if config.AppConfig.Otp.Production {
		// Production build
		classpath := "/app/libs/*:/app/classes:/app/resources"
		args := []string{
			"-Xmx4G",
			"-cp", classpath,
			"org.opentripplanner.standalone.OTPMain",
			arg, "--save", config.FullWorkingDir(),
		}
		cmd = exec.Command("java", args...)
		o.logger.Infof("Running OTP in PRODUCTION mode")
	} else {
		// Local build
		jarPath := config.JarPath()
		args := []string{
			"-Xmx4G",
			"-jar", jarPath,
			arg, "--save", config.FullWorkingDir(),
		}
		cmd = exec.Command("java", args...)
		o.logger.Infof("Running OTP in LOCAL mode (jar: %s)", jarPath)
	}

	cmd.Dir = config.FullWorkingDir()
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdout)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)

	o.mu.Lock()
	o.currentCmd = cmd
	o.mu.Unlock()

	o.logger.Infof("Starting OTP command: %s", arg)

	done := make(chan error, 1)
	go func() {
		done <- cmd.Run()
	}()

	select {
	case <-ctx.Done():
		o.logger.Warnf("Build stopped, killing OTP process...")

		if cmd.Process != nil {
			pid := cmd.Process.Pid
			if runtime.GOOS == "windows" {
				// Kill process tree on Windows
				killCmd := exec.Command("taskkill", "/PID", fmt.Sprint(pid), "/T", "/F")
				if err := killCmd.Run(); err != nil {
					o.logger.Errorf("Failed to taskkill PID=%d: %v", pid, err)
				}
			} else {
				// Unix: send SIGTERM first
				if err := cmd.Process.Signal(os.Interrupt); err != nil {
					o.logger.Warnf("Failed to send SIGINT to PID=%d: %v", pid, err)
				}
				go func() {
					<-time.After(2 * time.Second)
					_ = cmd.Process.Kill()
				}()
			}
			_, _ = cmd.Process.Wait()
		}

		o.mu.Lock()
		o.currentCmd = nil
		o.mu.Unlock()
		return stdout.String() + "\n" + stderr.String(), ErrBuildStopped

	case err := <-done:
		// Command finished normally
		o.mu.Lock()
		o.currentCmd = nil
		o.mu.Unlock()

		fullLog := stdout.String() + "\n" + stderr.String()

		if err != nil {
			o.logger.Errorf("OTP command failed: %v\n%s", err, fullLog)
			return fullLog, fmt.Errorf("OTP command failed: %w", err)
		}

		o.logger.Infof("OTP command completed successfully: %s", arg)
		return fullLog, nil
	}
}

func (o *OtpBuilderController) StopBuild() {
	o.mu.Lock()
	defer o.mu.Unlock()

	if !o.running {
		o.logger.Info("No OTP build running to stop")
		return
	}

	o.logger.Info("Stopping OTP build...")

	if o.cancel != nil {
		o.cancel()
	}

	o.running = false
}

func (o *OtpBuilderController) cleanupOldBuildFiles() {
	workDir := config.FullWorkingDir()

	// Remove all zip files
	files, err := os.ReadDir(workDir)
	if err == nil {
		for _, f := range files {
			if strings.HasSuffix(f.Name(), ".zip") {
				os.Remove(filepath.Join(workDir, f.Name()))
			}
		}
	}

	// Remove extracted directory
	os.RemoveAll(filepath.Join(workDir, "netex_extract"))

	// Remove build-config.json
	os.Remove(filepath.Join(workDir, "build-config.json"))

	// Remove graph.obj
	os.Remove(filepath.Join(workDir, "graph.obj"))

	o.logger.Infof("Cleaned up old build files in %s", workDir)
}
