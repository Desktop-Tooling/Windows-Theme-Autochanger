package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/dev-centr/app-essentials/packages/go/appessentials"
	"github.com/getlantern/systray"
	"github.com/lxn/walk"
	"github.com/lxn/walk/declarative"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"windows-theme-autochanger/service"
)

const appVersion = "0.1.0"

var appEssentials *appessentials.Manager

func ensureEssentials() *appessentials.Manager {
	if appEssentials != nil {
		return appEssentials
	}
	appEssentials = appessentials.NewManager(appessentials.Config{
		AppID:    "windows-theme-autochanger",
		AppName:  "Windows Theme Autochanger",
		Version:  appVersion,
		BuildID:  appVersion,
		RepoSlug: "Desktop-Tooling/Windows-Theme-Autochanger",
		Toolkit:  "Go + walk + systray",
		DaemonStatusProvider: func() string {
			m, err := mgr.Connect()
			if err != nil {
				return "service manager unavailable"
			}
			defer m.Disconnect()
			s, err := m.OpenService(service.ServiceName)
			if err != nil {
				return "service not installed"
			}
			defer s.Close()
			st, err := s.Query()
			if err != nil {
				return "service state unknown"
			}
			if st.State == svc.Running {
				return "service running"
			}
			return "service stopped"
		},
		OnBeforeApply: func() {
			m, err := mgr.Connect()
			if err != nil {
				return
			}
			defer m.Disconnect()
			s, err := m.OpenService(service.ServiceName)
			if err != nil {
				return
			}
			defer s.Close()
			_, _ = s.Control(svc.Stop)
		},
		OnRequestQuit: func() {
			systray.Quit()
			os.Exit(0)
		},
	})
	return appEssentials
}

func init() {
	ensureEssentials()
}

func openUpdatesDiagnosticsWindow() {
	m := ensureEssentials()
	snap := m.Snapshot()

	var dlg *walk.MainWindow
	var verLbl, statusLbl, feedbackLbl, logPathLbl, logsDirLbl *walk.Label
	var checkBtn, installBtn *walk.PushButton
	var autoCb, verboseCb *walk.CheckBox
	var debugBox *walk.TextEdit

	refresh := func(s appessentials.Snapshot) {
		if verLbl != nil {
			_ = verLbl.SetText(fmt.Sprintf("v%s  |  build %s  |  channel: %s", s.CurrentVersion, s.BuildID, s.InstallChannel))
		}
		if statusLbl != nil {
			msg := s.StatusMessage
			if s.ManagedCommand != "" {
				msg += " (" + s.ManagedCommand + ")"
			}
			_ = statusLbl.SetText(msg)
		}
		if installBtn != nil {
			installBtn.SetVisible(s.CanApply)
			installBtn.SetEnabled(s.CanApply)
		}
		if autoCb != nil {
			autoCb.SetChecked(s.AutoCheckEnabled)
		}
		if verboseCb != nil {
			verboseCb.SetChecked(s.VerboseLogging)
		}
		if debugBox != nil {
			_ = debugBox.SetText(strings.ReplaceAll(s.DebugReportMarkdown, "\n", "\r\n"))
		}
		if logPathLbl != nil {
			_ = logPathLbl.SetText("Active log file: " + s.LogFilePath)
		}
		if logsDirLbl != nil {
			_ = logsDirLbl.SetText("Logs folder: " + s.LogsDir)
		}
	}

	if err := (declarative.MainWindow{
		AssignTo: &dlg,
		Title:    "Settings — Updates & Diagnostics",
		MinSize:  declarative.Size{Width: 640, Height: 600},
		Size:     declarative.Size{Width: 680, Height: 640},
		Layout:   declarative.VBox{MarginsZero: false},
		Children: []declarative.Widget{
			declarative.ScrollView{
				Layout: declarative.VBox{},
				Children: []declarative.Widget{
					declarative.GroupBox{
						Title:  "Version & Updates",
						Layout: declarative.VBox{},
						Children: []declarative.Widget{
							declarative.Label{
								AssignTo: &verLbl,
								Text:     fmt.Sprintf("v%s  |  build %s  |  channel: %s", snap.CurrentVersion, snap.BuildID, snap.InstallChannel),
							},
							declarative.Label{
								AssignTo: &statusLbl,
								Text:     snap.StatusMessage,
							},
							declarative.Composite{
								Layout: declarative.HBox{MarginsZero: true},
								Children: []declarative.Widget{
									declarative.PushButton{
										AssignTo: &checkBtn,
										Text:     "Check for updates",
										OnClicked: func() {
											if checkBtn != nil {
												checkBtn.SetEnabled(false)
											}
											go func() {
												next := m.CheckForUpdates()
												if dlg != nil {
													dlg.Synchronize(func() {
														refresh(next)
														if checkBtn != nil {
															checkBtn.SetEnabled(true)
														}
													})
												}
											}()
										},
									},
									declarative.PushButton{
										AssignTo: &installBtn,
										Text:     "Install update & restart",
										Visible:  snap.CanApply,
										Enabled:  snap.CanApply,
										OnClicked: func() {
											go func() {
												if err := m.InstallUpdate(); err != nil && feedbackLbl != nil && dlg != nil {
													dlg.Synchronize(func() {
														_ = feedbackLbl.SetText("Update failed: " + err.Error())
													})
												}
											}()
										},
									},
									declarative.HSpacer{},
								},
							},
							declarative.CheckBox{
								AssignTo: &autoCb,
								Text:     "Check automatically on startup",
								Checked:  snap.AutoCheckEnabled,
								OnClicked: func() {
									if autoCb != nil {
										m.SetAutoCheck(autoCb.Checked())
									}
								},
							},
						},
					},
					declarative.GroupBox{
						Title:  "Debug Information",
						Layout: declarative.VBox{},
						Children: []declarative.Widget{
							declarative.TextEdit{
								AssignTo: &debugBox,
								ReadOnly: true,
								VScroll:  true,
								MinSize:  declarative.Size{Width: 580, Height: 160},
								Text:     strings.ReplaceAll(snap.DebugReportMarkdown, "\n", "\r\n"),
							},
							declarative.Composite{
								Layout: declarative.HBox{MarginsZero: true},
								Children: []declarative.Widget{
									declarative.PushButton{
										Text: "Copy debug info",
										OnClicked: func() {
											ok := m.CopyDebugInfo()
											if feedbackLbl != nil {
												if ok {
													_ = feedbackLbl.SetText("Copied redacted debug info to clipboard.")
												} else {
													_ = feedbackLbl.SetText("Clipboard copy failed.")
												}
											}
										},
									},
									declarative.PushButton{
										Text: "Export debug dump...",
										OnClicked: func() {
											out, err := m.ExportDebugDump()
											if feedbackLbl != nil {
												if err != nil {
													_ = feedbackLbl.SetText("Export failed: " + err.Error())
												} else {
													_ = feedbackLbl.SetText("Exported: " + out)
												}
											}
										},
									},
									declarative.Label{
										AssignTo: &feedbackLbl,
										Text:     "",
									},
									declarative.HSpacer{},
								},
							},
						},
					},
					declarative.GroupBox{
						Title:  "Application Logs",
						Layout: declarative.VBox{},
						Children: []declarative.Widget{
							declarative.Label{
								AssignTo: &logPathLbl,
								Text:     "Active log file: " + snap.LogFilePath,
							},
							declarative.Label{
								AssignTo: &logsDirLbl,
								Text:     "Logs folder: " + snap.LogsDir,
							},
							declarative.Composite{
								Layout: declarative.HBox{MarginsZero: true},
								Children: []declarative.Widget{
									declarative.PushButton{
										Text:      "Open log file",
										OnClicked: func() { _ = m.OpenLogFile() },
									},
									declarative.PushButton{
										Text:      "Open logs folder",
										OnClicked: func() { _ = m.OpenLogsFolder() },
									},
									declarative.HSpacer{},
								},
							},
							declarative.CheckBox{
								AssignTo: &verboseCb,
								Text:     "Debug logging (verbose)",
								Checked:  snap.VerboseLogging,
								OnClicked: func() {
									if verboseCb != nil {
										m.SetVerboseLogging(verboseCb.Checked())
									}
								},
							},
						},
					},
				},
			},
		},
	}.Create()); err != nil {
		showError("Updates & Diagnostics error", err)
		return
	}

	refresh(snap)
	dlg.Show()
}
