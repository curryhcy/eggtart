package utils

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ffmpeg 可执行文件路径，支持多种查找方式
var ffmpegPath = findFFmpeg()

// 浏览器原生不支持播放、需要转换为 MP3 的音频格式
var nonPlayableAudioExts = map[string]bool{
	".amr":  true,
	".wma":  true,
	".ape":  true,
	".flac": true,
	".ogg":  true,
	".ac3":  true,
	".au":   true,
	".aiff": true,
	".aif":  true,
	".opus": true,
	".mka":  true,
}

// findFFmpeg 查找 ffmpeg 可执行文件
func findFFmpeg() string {
	// 1. 尝试从 PATH 中查找
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		return path
	}

	// 2. 尝试常见安装路径（本地开发）
	searchPaths := []string{
		os.Getenv("LOCALAPPDATA") + `\Microsoft\WinGet\Packages\Gyan.FFmpeg_Microsoft.Winget.Source_8wekyb3d8bbwe\ffmpeg-8.1.1-full_build\bin\ffmpeg.exe`,
		`C:\Program Files\ffmpeg\bin\ffmpeg.exe`,
		`C:\ffmpeg\bin\ffmpeg.exe`,
		`/usr/bin/ffmpeg`,
		`/usr/local/bin/ffmpeg`,
	}

	for _, p := range searchPaths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	return "ffmpeg" // 最后回退到直接调用
}

// NeedsAudioConversion 检查文件是否需要转换为 MP3
// 通过扩展名判断，返回 true 表示需要转换
func NeedsAudioConversion(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return nonPlayableAudioExts[ext]
}

// ConvertAudioToMp3 将音频字节转换为 MP3 字节
// 依赖系统安装 ffmpeg，支持 AMR/WMA/APE/FLAC/OGG 等格式
func ConvertAudioToMp3(audioData []byte) ([]byte, error) {
	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg"
	}

	cmd := exec.Command(ffmpegPath, "-i", "pipe:0", "-f", "mp3", "pipe:1")
	cmd.Stdin = bytes.NewReader(audioData)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, ErrConversionFailed{stderr: stderr.String()}
	}

	if stdout.Len() == 0 {
		return nil, ErrConversionFailed{stderr: stderr.String()}
	}

	return stdout.Bytes(), nil
}

// ErrConversionFailed 音频转换失败错误
type ErrConversionFailed struct {
	stderr string
}

func (e ErrConversionFailed) Error() string {
	return "audio to mp3 conversion failed: " + e.stderr
}

// SetFFmpegPath 手动设置 ffmpeg 路径（用于配置覆盖）
func SetFFmpegPath(path string) {
	ffmpegPath = path
}

// GetFFmpegPath 获取当前使用的 ffmpeg 路径
func GetFFmpegPath() string {
	return ffmpegPath
}

// IsFFmpegAvailable 检查 ffmpeg 是否可用
func IsFFmpegAvailable() bool {
	if ffmpegPath == "" {
		return false
	}
	_, err := exec.LookPath(ffmpegPath)
	if err == nil {
		return true
	}
	if filepath.IsAbs(ffmpegPath) {
		_, statErr := os.Stat(ffmpegPath)
		return statErr == nil
	}
	return false
}

