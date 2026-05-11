package loader

import (
	"strings"
	"testing"
)

func TestProgressBarString(t *testing.T) {
	pb := NewProgressBar(100)

	// 初始状态
	result := pb.String()
	if !strings.Contains(result, "0/100") {
		t.Errorf("Expected progress to show 0/100, got %s", result)
	}

	// 更新进度
	pb.SetCompleted(50)
	result = pb.String()
	if !strings.Contains(result, "50/100") {
		t.Errorf("Expected progress to show 50/100, got %s", result)
	}
	if !strings.Contains(result, "50%") {
		t.Errorf("Expected progress to show 50%%, got %s", result)
	}
}

func TestProgressBarPercentage(t *testing.T) {
	pb := NewProgressBar(100)

	if pb.Percentage() != 0 {
		t.Errorf("Expected 0%%, got %d%%", pb.Percentage())
	}

	pb.SetCompleted(75)
	if pb.Percentage() != 75 {
		t.Errorf("Expected 75%%, got %d%%", pb.Percentage())
	}

	// 测试零总数
	pbZero := NewProgressBar(0)
	if pbZero.Percentage() != 0 {
		t.Errorf("Expected 0%% for zero total, got %d%%", pbZero.Percentage())
	}
}

func TestProgressBarIncrement(t *testing.T) {
	pb := NewProgressBar(10)

	pb.Increment()
	if pb.Completed != 1 {
		t.Errorf("Expected Completed=1, got %d", pb.Completed)
	}

	pb.Increment()
	pb.Increment()
	if pb.Completed != 3 {
		t.Errorf("Expected Completed=3, got %d", pb.Completed)
	}
}

func TestRealTimeProgressTracker(t *testing.T) {
	total := 100
	var lastProgress *ProgressBar

	callback := func(p *ProgressBar) {
		lastProgress = p
	}

	tracker := NewRealTimeProgressTracker(total, callback)
	tracker.Start()

	// 模拟处理
	for i := 0; i < 50; i++ {
		tracker.Increment()
	}
	tracker.SetCompleted(50)

	tracker.Stop()

	if lastProgress == nil {
		t.Errorf("Callback was never called")
	}
	if lastProgress.Completed != 50 {
		t.Errorf("Expected Completed=50, got %d", lastProgress.Completed)
	}
}

func TestPrintProgress(t *testing.T) {
	pb := NewProgressBar(100)
	pb.SetCompleted(25)

	// 测试打印不崩溃
	PrintProgress(pb)
	ClearProgress()
}

func TestProgressBarConcurrent(t *testing.T) {
	pb := NewProgressBar(1000)

	// 并发更新
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				pb.Increment()
			}
			done <- true
		}()
	}

	// 等待所有 goroutine 完成
	for i := 0; i < 10; i++ {
		<-done
	}

	if pb.Completed != 1000 {
		t.Errorf("Expected Completed=1000, got %d", pb.Completed)
	}
}
