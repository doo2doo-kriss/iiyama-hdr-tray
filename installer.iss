; iiyama HDR Tray 1.8.1 — premium Inno Setup dark installer
; Requires Inno Setup 7.x. Validate the built installer on Windows before release.
; Installation is per-user. No administrator rights, no PowerShell, no compiling
; the app, no networking and no changes to other applications' startup entries.
; Unofficial community project, not affiliated with iiyama.

#define MyAppName "iiyama HDR Tray"
#define MyAppVersion "1.8.1"
#define MyAppExe "IiyamaHDRTray.exe"
#define MyAppId "iiyamaHDRTray_Community"

[Setup]
AppId={#MyAppId}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher=iiyama HDR Tray community (unofficial)
DefaultDirName={localappdata}\Programs\iiyama HDR Tray
DefaultGroupName=iiyama HDR Tray
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
DisableProgramGroupPage=yes
DisableReadyPage=yes
UsePreviousAppDir=yes
UsePreviousTasks=yes
UsePreviousLanguage=yes
LanguageDetectionMethod=none
ShowLanguageDialog=yes
; Clean, native dark UI. Requires Inno Setup 6.6+ / 7.x.
WizardStyle=modern dark polar includetitlebar hidebevels
WizardSizePercent=125,120
WizardImageFile=assets\welcome.png
WizardSmallImageFile=assets\header.png
WizardImageBackColor=#0D1726
WizardSmallImageBackColor=#102031
SetupIconFile=assets\app.ico
UninstallDisplayIcon={app}\{#MyAppExe}
Compression=lzma2
SolidCompression=yes
OutputDir=dist
OutputBaseFilename=IiyamaHDRTray_1.8.1_Setup
CloseApplications=yes
RestartApplications=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "polish"; MessagesFile: "compiler:Languages\Polish.isl"

[CustomMessages]
english.AutoStart=Start iiyama HDR Tray with Windows
polish.AutoStart=Uruchamiaj iiyama HDR Tray z Windowsem
english.DesktopIcon=Create a desktop shortcut
polish.DesktopIcon=Utwórz skrót na pulpicie
english.LaunchApp=Launch iiyama HDR Tray
polish.LaunchApp=Uruchom iiyama HDR Tray

[Tasks]
Name: "autostart"; Description: "{cm:AutoStart}"; Flags: checkedonce
Name: "desktopicon"; Description: "{cm:DesktopIcon}"; Flags: unchecked

[Files]
; The bundled app is PRECOMPILED. Inno only copies it, it never builds it.
Source: "dist\IiyamaHDRTray.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "assets\app.ico"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{userprograms}\iiyama HDR Tray"; Filename: "{app}\{#MyAppExe}"; IconFilename: "{app}\app.ico"
Name: "{userdesktop}\iiyama HDR Tray"; Filename: "{app}\{#MyAppExe}"; IconFilename: "{app}\app.ico"; Tasks: desktopicon

[Registry]
; The ONLY Run value touched is IiyamaHDRTray. Never other apps.
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "IiyamaHDRTray"; ValueData: """{app}\{#MyAppExe}"""; Tasks: autostart; Flags: uninsdeletevalue
Root: HKCU; Subkey: "Software\IiyamaHDRTray"; ValueType: string; ValueName: "InstallPath"; ValueData: "{app}\{#MyAppExe}"; Flags: uninsdeletevalue

[Run]
Filename: "{app}\{#MyAppExe}"; Description: "{cm:LaunchApp}"; Flags: nowait postinstall skipifsilent

[Code]
var
  LegacyUninstall: string;

function InitializeSetup(): Boolean;
begin
  { Read old *specific* uninstaller metadata before any new changes. }
  LegacyUninstall := '';
  RegQueryStringValue(HKCU,
    'Software\Microsoft\Windows\CurrentVersion\Uninstall\IiyamaHDRTray',
    'UninstallString', LegacyUninstall);
  Result := True;
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  SettingsFile, AppLang: string;
begin
  if CurStep = ssPostInstall then
  begin
    { Do not overwrite any user preferences or logs from earlier versions. }
    SettingsFile := ExpandConstant('{localappdata}\IiyamaHDRTray\settings.ini');
    if not FileExists(SettingsFile) then
    begin
      if ForceDirectories(ExtractFileDir(SettingsFile)) then
      begin
        AppLang := 'en';
        if ActiveLanguage() = 'polish' then
          AppLang := 'pl';
        SaveStringToFile(SettingsFile, 'language=' + AppLang + #13#10, False);
      end;
    end;

    { If the user unchecks autostart on an upgrade, remove only our value. }
    if not WizardIsTaskSelected('autostart') then
      RegDeleteValue(HKCU, 'Software\Microsoft\Windows\CurrentVersion\Run',
        'IiyamaHDRTray');

    { Remove the obsolete legacy *registration* from the previous custom
      installer, but only when its uninstall command has the exact known name.
      Inno registers its own uninstaller under a separate ..._is1 key. }
    if (Pos('IiyamaHDRTray_Uninstall.exe', LegacyUninstall) > 0) and
       (Pos('--uninstall', LegacyUninstall) > 0) then
      RegDeleteKeyIncludingSubkeys(HKCU,
        'Software\Microsoft\Windows\CurrentVersion\Uninstall\IiyamaHDRTray');
    { Intentionally do not delete any legacy directory or data files. }
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
  begin
    { Remove only this app's autostart (including if it was enabled in-app). }
    RegDeleteValue(HKCU,
      'Software\Microsoft\Windows\CurrentVersion\Run',
      'IiyamaHDRTray');
    RegDeleteValue(HKCU, 'Software\IiyamaHDRTray', 'InstallPath');
    { Keep settings.ini and logs for a future reinstall. }
  end;
end;
