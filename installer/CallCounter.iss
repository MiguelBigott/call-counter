#define Version "1.0.1"

[Setup]
AppId={{4B797437-27B6-472E-95C3-CD55D96EBA50}
AppName=Call Counter
AppVersion={#Version}
AppPublisher=Miguel Bigott
AppPublisherURL=https://github.com/MiguelBigott/call-counter
DefaultDirName={localappdata}\Programs\Call Counter
DefaultGroupName=Call Counter
DisableProgramGroupPage=yes
DisableWelcomePage=no
PrivilegesRequired=lowest
MinVersion=10.0
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
SetupIconFile=..\favicon.ico
WizardSmallImageFile=logo-asistente.png
WizardStyle=modern
UninstallDisplayIcon={app}\CallCounter.ico
VersionInfoVersion={#Version}.0
OutputDir=..\dist
OutputBaseFilename=CallCounter-Setup-{#Version}-windows-x64
Compression=lzma2/max
SolidCompression=yes
RestartApplications=no

[Languages]
Name: "spanish"; MessagesFile: "compiler:Languages\Spanish.isl"

[Files]
Source: "..\dist\CallCounter.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\favicon.ico"; DestDir: "{app}"; DestName: "CallCounter.ico"; Flags: ignoreversion
Source: "{src}\llamadas.json"; DestDir: "{localappdata}\Call Counter"; Flags: external skipifsourcedoesntexist onlyifdoesntexist uninsneveruninstall
Source: "{src}\llamadas.json.tema"; DestDir: "{localappdata}\Call Counter"; Flags: external skipifsourcedoesntexist onlyifdoesntexist uninsneveruninstall

[Icons]
Name: "{userdesktop}\Call Counter"; Filename: "{app}\CallCounter.exe"; WorkingDir: "{app}"; IconFilename: "{app}\CallCounter.ico"
Name: "{userprograms}\Call Counter"; Filename: "{app}\CallCounter.exe"; WorkingDir: "{app}"; IconFilename: "{app}\CallCounter.ico"

[Run]
Filename: "{app}\CallCounter.exe"; WorkingDir: "{app}"; Description: "Abrir Call Counter"; Flags: nowait postinstall skipifsilent
