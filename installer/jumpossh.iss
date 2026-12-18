; Inno Setup 6 script. Build with build-installer.ps1 (needs JumpoSSH.exe in the project root).
#define AppName "JumpoSSH"
#ifndef AppVersion
  #error Pass the version: ISCC /DAppVersion=1.2.3 (installer/build-installer.ps1 reads it from the VERSION file)
#endif
#define AppExe "JumpoSSH.exe"

[Setup]
AppId={{FF4C62A1-BB54-401E-B66E-204C7E15CBF9}
AppName={#AppName}
AppVersion={#AppVersion}
AppVerName={#AppName} {#AppVersion}
AppPublisher=nergous
VersionInfoVersion={#AppVersion}
VersionInfoDescription={#AppName} setup
; The standard wizard: welcome, folder choice, Start menu folder, tasks, summary, progress, finish.
DefaultDirName={autopf}\JumpoSSH
DefaultGroupName={#AppName}
DisableWelcomePage=no
DisableDirPage=no
DisableProgramGroupPage=no
DisableReadyPage=no
AllowNoIcons=yes
; Per-user install by default (no administrator rights needed); the first page lets an admin install for all users.
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
ShowLanguageDialog=yes
UsePreviousLanguage=yes
OutputDir=..\dist
OutputBaseFilename=jumpossh-setup-{#AppVersion}
SetupIconFile=..\build\windows\icon.ico
UninstallDisplayIcon={app}\{#AppExe}
UninstallDisplayName={#AppName}
WizardStyle=modern
WizardImageFile=wizard\large-100.bmp,wizard\large-125.bmp,wizard\large-150.bmp,wizard\large-200.bmp
WizardSmallImageFile=wizard\small-100.bmp,wizard\small-125.bmp,wizard\small-150.bmp,wizard\small-200.bmp
Compression=lzma2
SolidCompression=yes
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
CloseApplications=yes
RestartApplications=no

[Languages]
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

[Files]
Source: "..\{#AppExe}"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\{cm:ShortcutName}"; Filename: "{app}\{#AppExe}"
Name: "{group}\{cm:UninstallProgram,{cm:ShortcutName}}"; Filename: "{uninstallexe}"
Name: "{autodesktop}\{cm:ShortcutName}"; Filename: "{app}\{#AppExe}"; Tasks: desktopicon

[Run]
Filename: "{app}\{#AppExe}"; Description: "{cm:LaunchProgram,{cm:ShortcutName}}"; Flags: nowait postinstall skipifsilent

[Registry]
; jumpossh://connect/<server> opens a saved server (per user, or for everybody when installed for all).
Root: HKA; Subkey: "Software\Classes\jumpossh"; ValueType: string; ValueName: ""; ValueData: "URL:JumpoSSH"; Flags: uninsdeletekey
Root: HKA; Subkey: "Software\Classes\jumpossh"; ValueType: string; ValueName: "URL Protocol"; ValueData: ""
Root: HKA; Subkey: "Software\Classes\jumpossh\DefaultIcon"; ValueType: string; ValueName: ""; ValueData: "{app}\{#AppExe},0"
Root: HKA; Subkey: "Software\Classes\jumpossh\shell\open\command"; ValueType: string; ValueName: ""; ValueData: """{app}\{#AppExe}"" ""%1"""

[UninstallDelete]
; WebView2 profile of the program (cache only, no user data).
Type: filesandordirs; Name: "{localappdata}\jumpossh"

[CustomMessages]
russian.ShortcutName=JumpoSSH
english.ShortcutName=JumpoSSH
russian.WebView2Missing=Не найден Microsoft Edge WebView2 Runtime, он нужен для окна программы.%nОн входит в Windows 11 и в обновлённую Windows 10. Скачайте его с https://go.microsoft.com/fwlink/p/?LinkId=2124703 и установите, затем запустите программу.%n%nПродолжить установку?
english.WebView2Missing=Microsoft Edge WebView2 Runtime was not found; the program window needs it.%nIt is part of Windows 11 and updated Windows 10. Download it from https://go.microsoft.com/fwlink/p/?LinkId=2124703 and install it, then start the program.%n%nContinue the installation?
russian.KeepSettings=Удалить также сохранённые серверы и пароли?%n%nСписок серверов (%1) и пароли в хранилище учётных данных Windows будут удалены.%nЕсли выбрать «Нет», они останутся и будут подхвачены при повторной установке.
english.KeepSettings=Also delete the saved servers and passwords?%n%nThe server list (%1) and the passwords in the Windows credential store will be removed.%nIf you choose No, they stay and will be picked up after a reinstall.

[Code]
var
  RemoveUserData: Boolean;

function WebView2Installed(): Boolean;
var
  Key, v: String;
begin
  Key := 'SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}';
  Result := RegQueryStringValue(HKLM32, Key, 'pv', v) or
            RegQueryStringValue(HKLM64, Key, 'pv', v) or
            RegQueryStringValue(HKCU, Key, 'pv', v);
  if Result then
    Result := (v <> '') and (v <> '0.0.0.0');
end;

function InitializeSetup(): Boolean;
begin
  Result := True;
  if not WebView2Installed() then
    Result := MsgBox(CustomMessage('WebView2Missing'), mbConfirmation, MB_YESNO) = IDYES;
end;

function SettingsDir(): String;
begin
  Result := ExpandConstant('{userappdata}\jumpossh');
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  ResultCode: Integer;
begin
  if CurUninstallStep = usUninstall then
  begin
    // Ask before the files go: the program itself deletes the passwords it stored.
    RemoveUserData := False;
    if DirExists(SettingsDir()) and not UninstallSilent() then
      RemoveUserData := MsgBox(FmtMessage(CustomMessage('KeepSettings'), [SettingsDir()]), mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES;
    if RemoveUserData then
      Exec(ExpandConstant('{app}\{#AppExe}'), '--purge-secrets', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  end;
  if (CurUninstallStep = usPostUninstall) and RemoveUserData then
    DelTree(SettingsDir(), True, True, True);
end;
