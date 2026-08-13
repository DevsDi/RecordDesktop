package recording

import (
	"os"
	"path/filepath"
	"testing"
)

// TestOutputManagerCreate 测试创建输出管理器
func TestOutputManagerCreate(t *testing.T) {
	// 使用临时目录
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 验证输出目录
	if mgr.GetOutputDir() != tmpDir {
		t.Errorf("输出目录不匹配: 期望 %s, 实际 %s", tmpDir, mgr.GetOutputDir())
	}
}

// TestOutputManagerCreateDefaultDir 测试创建输出管理器时使用空目录
func TestOutputManagerCreateDefaultDir(t *testing.T) {
	// 空目录参数，应能创建管理器
	mgr := NewOutputManager("")
	if mgr == nil {
		t.Fatal("管理器不应为nil")
	}

	// 输出目录应为空字符串（后续调用时会使用默认目录）
	if mgr.GetOutputDir() != "" {
		t.Errorf("空目录参数时输出目录应为空字符串，实际为: %s", mgr.GetOutputDir())
	}
}

// TestOutputManagerSetOutputDir 测试设置输出目录
func TestOutputManagerSetOutputDir(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 修改输出目录
	newDir := filepath.Join(tmpDir, "subdir", "recordings")
	mgr.SetOutputDir(newDir)

	if mgr.GetOutputDir() != newDir {
		t.Errorf("输出目录应更新为 %s, 实际为 %s", newDir, mgr.GetOutputDir())
	}
}

// TestGenerateFileName 测试生成文件名
func TestGenerateFileName(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 测试生成MP4文件名
	mp4Path, err := mgr.GenerateFileName("mp4")
	if err != nil {
		t.Fatalf("生成MP4文件名失败: %v", err)
	}

	// 验证扩展名
	if filepath.Ext(mp4Path) != ".mp4" {
		t.Errorf("文件扩展名应为.mp4, 实际为: %s", filepath.Ext(mp4Path))
	}

	// 验证路径在输出目录中
	if filepath.Dir(mp4Path) != tmpDir {
		t.Errorf("文件路径应在输出目录中: 期望 %s, 实际 %s", tmpDir, filepath.Dir(mp4Path))
	}

	// 测试生成MKV文件名
	mkvPath, err := mgr.GenerateFileName("mkv")
	if err != nil {
		t.Fatalf("生成MKV文件名失败: %v", err)
	}

	if filepath.Ext(mkvPath) != ".mkv" {
		t.Errorf("文件扩展名应为.mkv, 实际为: %s", filepath.Ext(mkvPath))
	}

	// 验证两次生成的文件名不同（带时间戳+序号机制）
	if mp4Path == mkvPath {
		t.Error("不同格式的文件名不应相同")
	}
}

// TestGenerateFileNameDedup 测试文件名去重机制
func TestGenerateFileNameDedup(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 第一次生成文件名
	path1, err := mgr.GenerateFileName("mp4")
	if err != nil {
		t.Fatalf("第一次生成文件名失败: %v", err)
	}

	// 创建该文件（模拟文件已存在）
	if err := os.WriteFile(path1, []byte("fake video data"), 0644); err != nil {
		t.Fatalf("创建测试文件失败: %v", err)
	}

	// 第二次生成文件名，应自动添加序号去重
	path2, err := mgr.GenerateFileName("mp4")
	if err != nil {
		t.Fatalf("第二次生成文件名失败: %v", err)
	}

	// 两个路径不应相同
	if path1 == path2 {
		t.Error("去重后文件名不应与已存在的文件名相同")
	}

	// 第二个文件也应有.mp4扩展名
	if filepath.Ext(path2) != ".mp4" {
		t.Errorf("第二个文件扩展名应为.mp4, 实际为: %s", filepath.Ext(path2))
	}
}

// TestGenerateFileNameWithTemplate 测试使用自定义模板生成文件名
func TestGenerateFileNameWithTemplate(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 设置自定义文件名模板
	mgr.SetFileNameTemplate("REC_{date}_{time}")

	path, err := mgr.GenerateFileName("mp4")
	if err != nil {
		t.Fatalf("使用模板生成文件名失败: %v", err)
	}

	// 验证文件名包含REC_前缀
	baseName := filepath.Base(path)
	if len(baseName) < 4 || baseName[:4] != "REC_" {
		t.Errorf("文件名应以REC_开头，实际为: %s", baseName)
	}

	// 验证扩展名
	if filepath.Ext(path) != ".mp4" {
		t.Errorf("文件扩展名应为.mp4, 实际为: %s", filepath.Ext(path))
	}
}

// TestGenerateFileNameWithIndexTemplate 测试带序号占位符的模板
func TestGenerateFileNameWithIndexTemplate(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 设置带{index}占位符的模板
	mgr.SetFileNameTemplate("Video_{date}_{index}")

	// 第一次生成
	path1, err := mgr.GenerateFileName("mp4")
	if err != nil {
		t.Fatalf("第一次生成文件名失败: %v", err)
	}

	// 创建该文件以触发去重
	os.WriteFile(path1, []byte("data"), 0644)

	// 第二次生成（应使用{index}占位符）
	path2, err := mgr.GenerateFileName("mp4")
	if err != nil {
		t.Fatalf("第二次生成文件名失败: %v", err)
	}

	// 验证两个路径不同
	if path1 == path2 {
		t.Error("带index模板的去重文件名不应相同")
	}
}

// TestEnsureOutputDir 测试创建输出目录
func TestEnsureOutputDir(t *testing.T) {
	// 使用一个不存在的嵌套目录
	tmpDir := t.TempDir()
	nestedDir := filepath.Join(tmpDir, "recordings", "2026", "08")

	mgr := NewOutputManager(nestedDir)

	// 确保目录不存在
	if _, err := os.Stat(nestedDir); !os.IsNotExist(err) {
		t.Fatal("测试前目录不应存在")
	}

	// 调用EnsureOutputDir创建目录
	if err := mgr.EnsureOutputDir(); err != nil {
		t.Fatalf("创建输出目录失败: %v", err)
	}

	// 验证目录已创建
	info, err := os.Stat(nestedDir)
	if err != nil {
		t.Fatalf("输出目录应已创建: %v", err)
	}
	if !info.IsDir() {
		t.Error("创建的路径应为目录")
	}
}

// TestEnsureOutputDirEmptyPath 测试空路径时创建默认目录
func TestEnsureOutputDirEmptyPath(t *testing.T) {
	// 空输出目录，应使用默认用户视频目录
	mgr := NewOutputManager("")

	err := mgr.EnsureOutputDir()
	if err != nil {
		t.Fatalf("空路径EnsureOutputDir不应失败: %v", err)
	}

	// 验证输出目录已被设置为默认值
	outputDir := mgr.GetOutputDir()
	if outputDir == "" {
		t.Error("EnsureOutputDir后输出目录不应为空")
	}

	// 清理：删除创建的默认目录
	defer os.RemoveAll(outputDir)
}

// TestEnsureOutputDirAlreadyExists 测试目录已存在时不报错
func TestEnsureOutputDirAlreadyExists(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 目录已存在，再次调用不应报错
	if err := mgr.EnsureOutputDir(); err != nil {
		t.Fatalf("目录已存在时EnsureOutputDir不应失败: %v", err)
	}
}

// TestGetFileInfoExisting 测试获取已存在文件的信息
func TestGetFileInfoExisting(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 创建测试文件
	testFile := filepath.Join(tmpDir, "test_recording.mp4")
	testData := []byte("fake video content for testing")
	if err := os.WriteFile(testFile, testData, 0644); err != nil {
		t.Fatalf("创建测试文件失败: %v", err)
	}

	// 获取文件信息
	info, err := mgr.GetFileInfo(testFile)
	if err != nil {
		t.Fatalf("获取文件信息失败: %v", err)
	}

	// 验证文件信息
	if info.FileName != "test_recording.mp4" {
		t.Errorf("文件名应为test_recording.mp4, 实际为: %s", info.FileName)
	}
	if info.FilePath != testFile {
		t.Errorf("文件路径不匹配: 期望 %s, 实际 %s", testFile, info.FilePath)
	}
	if info.FileSize != int64(len(testData)) {
		t.Errorf("文件大小应为 %d, 实际为 %d", len(testData), info.FileSize)
	}
	if info.Format != "mp4" {
		t.Errorf("格式应为mp4, 实际为: %s", info.Format)
	}
	if !info.IsAvailable {
		t.Error("文件应可用")
	}
}

// TestGetFileInfoNonExisting 测试获取不存在文件的信息
func TestGetFileInfoNonExisting(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 查询不存在的文件
	testFile := filepath.Join(tmpDir, "nonexistent.mp4")
	info, err := mgr.GetFileInfo(testFile)
	if err != nil {
		t.Fatalf("获取不存在文件的信息不应返回错误: %v", err)
	}

	// 文件应标记为不可用
	if info.IsAvailable {
		t.Error("不存在的文件应标记为不可用")
	}
}

// TestListRecordingsEmpty 测试列出空目录的录制文件
func TestListRecordingsEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	recordings, err := mgr.ListRecordings()
	if err != nil {
		t.Fatalf("列出录制文件失败: %v", err)
	}

	if len(recordings) != 0 {
		t.Errorf("空目录应有0个录制文件，实际有: %d", len(recordings))
	}
}

// TestListRecordingsFilter 测试列出录制文件时过滤非录制文件
func TestListRecordingsFilter(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewOutputManager(tmpDir)

	// 创建各种类型的文件
	os.WriteFile(filepath.Join(tmpDir, "video1.mp4"), []byte("data"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "video2.mkv"), []byte("data"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "readme.txt"), []byte("data"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "image.png"), []byte("data"), 0644)

	recordings, err := mgr.ListRecordings()
	if err != nil {
		t.Fatalf("列出录制文件失败: %v", err)
	}

	// 应只包含mp4和mkv文件
	if len(recordings) != 2 {
		t.Errorf("应有2个录制文件，实际有: %d", len(recordings))
	}
}
