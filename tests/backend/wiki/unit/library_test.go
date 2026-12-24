package wiki_test

import (
	"context"
	"slices"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/models"
	service "github.com/art-83/elden-guide-desktop/src/services/wiki"
)

type fakeInstaller struct {
	calls   []bool
	active  string
	removed string
}

func (f *fakeInstaller) Editions(context.Context) ([]models.WikiEdition, error) {
	return []models.WikiEdition{{ID: "a", Current: true}}, nil
}

func (f *fakeInstaller) Progress() models.WikiProgress {
	return models.WikiProgress{Stage: "copying", Done: 1, Total: 2}
}

func (f *fakeInstaller) Remove(_ context.Context, id string) error {
	f.removed = id
	return nil
}

func (f *fakeInstaller) Activate(_ context.Context, id string) error {
	f.active = id
	return nil
}

func (f *fakeInstaller) Choose(_ context.Context, folder bool) (models.WikiPackage, error) {
	f.calls = append(f.calls, folder)
	return models.WikiPackage{Build: "new"}, nil
}

func TestInstallTakesNoPathFromTheInterface(t *testing.T) {
	fake := &fakeInstaller{}
	install := service.Install{Context: t.Context(), Library: fake}
	for _, args := range [][]any{{}, {"/tmp/wiki.zip"}, {"folder", "/tmp"}, {"package"}, {true}} {
		if _, err := install.Execute(args...); err == nil || len(fake.calls) != 0 {
			t.Fatal("accepted", args)
		}
	}
	for _, source := range []string{"file", "folder"} {
		result, err := install.Execute(source)
		if info, ok := result.(models.WikiPackage); err != nil || !ok || info.Build != "new" {
			t.Fatal(result, err)
		}
	}
	if !slices.Equal(fake.calls, []bool{false, true}) {
		t.Fatal(fake.calls)
	}
}

func TestLibraryServicesValidateRequests(t *testing.T) {
	fake := &fakeInstaller{}
	activate := service.Activate{Context: t.Context(), Library: fake}
	for _, args := range [][]any{{}, {1}, {"a", "b"}} {
		if _, err := activate.Execute(args...); err == nil || fake.active != "" {
			t.Fatal("accepted", args)
		}
	}
	if _, err := activate.Execute("a"); err != nil || fake.active != "a" {
		t.Fatal(fake.active, err)
	}
	progress := service.Progress{Library: fake}
	if _, err := progress.Execute("x"); err == nil {
		t.Fatal("accepted an argument")
	}
	if state, err := progress.Execute(); err != nil || state != fake.Progress() {
		t.Fatal(state, err)
	}
	remove := service.Remove{Context: t.Context(), Library: fake}
	for _, args := range [][]any{{}, {1}, {"a", "b"}} {
		if _, err := remove.Execute(args...); err == nil || fake.removed != "" {
			t.Fatal("accepted", args)
		}
	}
	if _, err := remove.Execute("b"); err != nil || fake.removed != "b" {
		t.Fatal(fake.removed, err)
	}
	editions := service.Editions{Context: t.Context(), Library: fake}
	if _, err := editions.Execute("x"); err == nil {
		t.Fatal("accepted an argument")
	}
	result, err := editions.Execute()
	if list, ok := result.([]models.WikiEdition); err != nil || !ok || len(list) != 1 {
		t.Fatal(result, err)
	}
}
