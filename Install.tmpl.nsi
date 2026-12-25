!include StrFunc.nsh
${Using:StrFunc} StrRep
!include nsDialogs.nsh
!include LogicLib.nsh

Unicode true
LoadLanguageFile "${NSISDIR}\Contrib\Language files\Japanese.nlf"
Name "BoxUtilsHelper"
OutFile "Install-__VERSION__.__ARCH__.exe"
InstallDir "$LOCALAPPDATA\BoxUtilsHelper"
RequestExecutionLevel user
XPStyle on

Var Dialog
Var Label
Var Text
Var Text_State

Page license
Page custom nsDialogsPage nsDialogsPageLeave
Page instfiles

LicenseData LICENSE

Function .onInit
    StrCpy $Text_State "gagpkhipmdbjnflmcfjjchoielldogmm"
FunctionEnd

Function nsDialogsPage
    nsDialogs::Create 1018
    Pop $Dialog

    ${If} $Dialog == error
        Abort
    ${EndIf}

    ${NSD_CreateLabel} 0 0 100% 12u "拡張機能のIDを入力してください。"
    Pop $Label

    ${NSD_CreateText} 0 13u 100% 12u $Text_State
    Pop $Text

    nsDialogs::Show
FunctionEnd

Function nsDialogsPageLeave
    ${NSD_GetText} $Text $Text_State
FunctionEnd

Section
    SetOutPath "$INSTDIR"
    File "boxutils-helper.exe"
    ; Expand the ASCII host manifest using standard NSIS commands.
    InitPluginsDir
    File /oname=$PLUGINSDIR\host.json "boxutils-helper.json"
    ClearErrors
    FileOpen $0 "$PLUGINSDIR\host.json" r
    IfErrors manifestError
    FileOpen $1 "$INSTDIR\boxutils-helper.json" w
    IfErrors manifestError
    manifestLoop:
        ClearErrors
        FileRead $0 $2
        IfErrors manifestDone
        ${StrRep} $2 "$2" "__EXTENSION_ID__" "$Text_State"
        FileWrite $1 "$2"
        IfErrors manifestError
        Goto manifestLoop
    manifestError:
        Abort "Native Messaging manifest could not be written."
    manifestDone:
    FileClose $0
    FileClose $1
    WriteUninstaller "$INSTDIR\Uninstall.exe"
    WriteRegStr HKCU "Software\Google\Chrome\NativeMessagingHosts\jp.toke.boxutils_helper" "" "$INSTDIR\boxutils-helper.json"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\jp.toke.boxutils_helper" "DisplayName" "BoxUtilsHelper"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\jp.toke.boxutils_helper" "DisplayVersion" "__VERSION__"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\jp.toke.boxutils_helper" "UninstallString" "$INSTDIR\Uninstall.exe"
    WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\jp.toke.boxutils_helper" "Publisher" "toke.jp"
SectionEnd

Section "Uninstall"
    Delete "$INSTDIR\Uninstall.exe"
    Delete "$INSTDIR\boxutils-helper.exe"
    Delete "$INSTDIR\boxutils-helper.json"
    Delete "$INSTDIR\boxutils-helper.json.old"
    RMDir "$INSTDIR"
    DeleteRegKey HKCU "Software\Google\Chrome\NativeMessagingHosts\jp.toke.boxutils_helper"
    DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\jp.toke.boxutils_helper"
SectionEnd
