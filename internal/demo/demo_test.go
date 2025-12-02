package demo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRegistry(t *testing.T) {
	r := NewRegistry()

	// 测试 Demo 数量
	demos := r.GetAll()
	if len(demos) < 8 {
		t.Errorf("expected at least 8 demos, got %d", len(demos))
	}

	// 测试获取特定 Demo
	testCases := []string{
		"linux-namespace",
		"linux-cgroup",
		"overlay-filesystem",
		"http-router",
		"middleware-chain",
		"context-object",
		"command-parsing",
		"flag-handling",
	}

	for _, id := range testCases {
		t.Run(id, func(t *testing.T) {
			demo := r.Get(id)
			if demo == nil {
				t.Errorf("demo %s not found", id)
				return
			}

			if demo.ID != id {
				t.Errorf("expected ID %s, got %s", id, demo.ID)
			}

			if demo.Title == "" {
				t.Error("demo title is empty")
			}

			if demo.Goal == "" {
				t.Error("demo goal is empty")
			}

			if len(demo.Steps) == 0 {
				t.Error("demo has no steps")
			}

			// 验证步骤顺序
			for i, step := range demo.Steps {
				if step.Order != i+1 {
					t.Errorf("step %d has wrong order: expected %d, got %d", i, i+1, step.Order)
				}
				if step.Title == "" {
					t.Errorf("step %d has empty title", i+1)
				}
			}
		})
	}
}

func TestRegistryHas(t *testing.T) {
	r := NewRegistry()

	if !r.Has("linux-namespace") {
		t.Error("expected linux-namespace to exist")
	}

	if r.Has("non-existent-demo") {
		t.Error("expected non-existent-demo to not exist")
	}
}

func TestUserProgress(t *testing.T) {
	p := NewUserProgress()

	// 测试初始状态
	if len(p.CompletedDemos) != 0 {
		t.Error("expected empty completed demos")
	}

	if p.IsCompleted("test-demo") {
		t.Error("expected demo to not be completed")
	}

	// 测试完成 Demo
	p.CompleteDemo("test-demo", "test-tech", 30)

	if !p.IsCompleted("test-demo") {
		t.Error("expected demo to be completed")
	}

	if len(p.UnlockedTechs) != 1 {
		t.Errorf("expected 1 unlocked tech, got %d", len(p.UnlockedTechs))
	}

	if p.TotalTime != 30 {
		t.Errorf("expected 30 minutes, got %d", p.TotalTime)
	}

	// 测试重复完成不会重复添加
	p.CompleteDemo("test-demo", "test-tech", 30)
	if len(p.CompletedDemos) != 1 {
		t.Errorf("expected 1 completed demo, got %d", len(p.CompletedDemos))
	}
}

func TestStepProgress(t *testing.T) {
	p := NewUserProgress()

	// 初始进度为 0
	if p.GetStepProgress("demo1") != 0 {
		t.Error("expected initial progress to be 0")
	}

	// 设置进度
	p.SetStepProgress("demo1", 3)
	if p.GetStepProgress("demo1") != 3 {
		t.Errorf("expected progress 3, got %d", p.GetStepProgress("demo1"))
	}

	// 更新进度
	p.SetStepProgress("demo1", 5)
	if p.GetStepProgress("demo1") != 5 {
		t.Errorf("expected progress 5, got %d", p.GetStepProgress("demo1"))
	}
}

func TestRunner(t *testing.T) {
	// 创建临时目录
	tmpDir, err := os.MkdirTemp("", "demo-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	runner := NewRunner(tmpDir)

	// 测试列出 Demo
	demos := runner.ListDemos()
	if len(demos) < 8 {
		t.Errorf("expected at least 8 demos, got %d", len(demos))
	}

	// 测试获取 Demo
	demo := runner.GetDemo("linux-namespace")
	if demo == nil {
		t.Fatal("linux-namespace demo not found")
	}

	// 测试开始 Demo
	_, err = runner.StartDemo("linux-namespace")
	if err != nil {
		t.Fatalf("failed to start demo: %v", err)
	}

	// 验证进度已保存
	progress := runner.GetProgress()
	if progress.CurrentDemo != "linux-namespace" {
		t.Errorf("expected current demo linux-namespace, got %s", progress.CurrentDemo)
	}

	// 测试获取当前步骤
	step, err := runner.GetCurrentStep()
	if err != nil {
		t.Fatalf("failed to get current step: %v", err)
	}
	if step.Order != 1 {
		t.Errorf("expected step order 1, got %d", step.Order)
	}

	// 测试前进步骤
	nextStep, err := runner.NextStep()
	if err != nil {
		t.Fatalf("failed to advance step: %v", err)
	}
	if nextStep != nil && nextStep.Order != 2 {
		t.Errorf("expected step order 2, got %d", nextStep.Order)
	}

	// 测试返回上一步
	prevStep, err := runner.PrevStep()
	if err != nil {
		t.Fatalf("failed to go back: %v", err)
	}
	if prevStep.Order != 1 {
		t.Errorf("expected step order 1, got %d", prevStep.Order)
	}
}

func TestRunnerProgressPersistence(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "demo-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// 第一个 runner 实例
	runner1 := NewRunner(tmpDir)
	runner1.StartDemo("http-router")
	runner1.NextStep()
	runner1.NextStep()

	// 第二个 runner 实例（应该加载保存的进度）
	runner2 := NewRunner(tmpDir)
	progress := runner2.GetProgress()

	if progress.CurrentDemo != "http-router" {
		t.Errorf("expected current demo http-router, got %s", progress.CurrentDemo)
	}

	if progress.CurrentStep != 2 {
		t.Errorf("expected step 2, got %d", progress.CurrentStep)
	}

	// 验证进度文件存在
	progressFile := filepath.Join(tmpDir, "progress.json")
	if _, err := os.Stat(progressFile); os.IsNotExist(err) {
		t.Error("progress file should exist")
	}
}

func TestDemoStatus(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "demo-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	runner := NewRunner(tmpDir)
	statuses := runner.GetAllDemoStatus()

	if len(statuses) < 8 {
		t.Errorf("expected at least 8 statuses, got %d", len(statuses))
	}

	// 初始状态应该都未完成
	for _, status := range statuses {
		if status.Completed {
			t.Errorf("demo %s should not be completed initially", status.ID)
		}
		if status.Progress != 0 {
			t.Errorf("demo %s should have 0 progress initially", status.ID)
		}
	}
}

func TestDemoPrerequisites(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "demo-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	runner := NewRunner(tmpDir)

	// middleware-chain 依赖 http-router
	demo := runner.GetDemo("middleware-chain")
	if demo == nil {
		t.Fatal("middleware-chain demo not found")
	}

	if len(demo.Prerequisites) == 0 {
		t.Error("middleware-chain should have prerequisites")
	}

	// 尝试开始未满足前置条件的 Demo
	_, err = runner.StartDemo("middleware-chain")
	if err == nil {
		t.Error("expected error for unmet prerequisites")
	}

	// 先完成前置 Demo
	runner.StartDemo("http-router")
	runner.CompleteCurrentDemo(20)

	// 现在应该可以开始
	_, err = runner.StartDemo("middleware-chain")
	if err != nil {
		t.Errorf("should be able to start after completing prerequisite: %v", err)
	}
}
