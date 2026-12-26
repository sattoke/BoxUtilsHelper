Unicode true
!include MUI2.nsh
!include StrFunc.nsh
${Using:StrFunc} StrRep
!include nsDialogs.nsh
!include LogicLib.nsh

Name "BoxUtilsHelper"
OutFile "__INSTALLER__"
InstallDir "$LOCALAPPDATA\BoxUtilsHelper"
RequestExecutionLevel user

!define STORE_ID "gagpkhipmdbjnflmcfjjchoielldogmm"
Var ExistingID
Var ExtensionID
Var DeveloperMode
Var CustomID
Var StoreChoice
Var DevChoice
Var IDHelp
Var IDInput

!insertmacro MUI_PAGE_LICENSE "LICENSE"
Page custom ExtensionPage ExtensionLeave
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Japanese"

LangString PageTitle ${LANG_ENGLISH} "Connect to BoxUtils"
LangString PageTitle ${LANG_JAPANESE} "BoxUtils との接続"
LangString PageHint ${LANG_ENGLISH} "How did you install the BoxUtils extension in Chrome?"
LangString PageHint ${LANG_JAPANESE} "Chrome 拡張機能 BoxUtils のインストール方法を選んでください。"
LangString StoreOption ${LANG_ENGLISH} "Chrome Web Store (recommended)"
LangString StoreOption ${LANG_JAPANESE} "Chrome ウェブストアからインストールした方（通常はこちら）"
LangString StoreHint ${LANG_ENGLISH} "For the store version, keep this selection and click Install."
LangString StoreHint ${LANG_JAPANESE} "ストア版をお使いの場合は、このまま「インストール」を押してください。"
LangString DevOption ${LANG_ENGLISH} "Developers — unpacked BoxUtils or a custom extension ID"
LangString DevOption ${LANG_JAPANESE} "開発者向け — 展開した拡張機能を読み込んだ方・別の ID を使う方"
LangString IDPrompt ${LANG_ENGLISH} "Paste the extension ID from BoxUtils options → Setup → BoxUtilsHelper. You can also find it at chrome://extensions with Developer mode on. Only the extension with this ID can connect."
LangString IDPrompt ${LANG_JAPANESE} "BoxUtils の「オプション」→「セットアップ」→「BoxUtilsHelper」から拡張機能 ID をコピーし、下に貼り付けてください。chrome://extensions でデベロッパー モードを有効にしても確認できます。この ID の拡張機能だけが接続できます。"
LangString InvalidID ${LANG_ENGLISH} "Enter the 32-character BoxUtils extension ID using only lowercase letters a through p. Do not include a URL or spaces."
LangString InvalidID ${LANG_JAPANESE} "BoxUtils の拡張機能 ID は半角小文字の a～p だけで構成される 32 文字です。URL や空白を含めずに貼り付けてください。"
LangString ManifestError ${LANG_ENGLISH} "Could not write the BoxUtilsHelper connection settings."
LangString ManifestError ${LANG_JAPANESE} "BoxUtilsHelper の接続設定を書き込めませんでした。"

LangString UpdateHint ${LANG_ENGLISH} "Your existing connection is selected. Click Install to keep it, or change it below."
LangString UpdateHint ${LANG_JAPANESE} "現在の接続設定を選択しています。このまま「インストール」を押すと設定を引き継ぎます。"
LangString ReadError ${LANG_ENGLISH} "Could not identify a single registered BoxUtils extension ID. Continue and replace the connection settings with a new selection?"
LangString ReadError ${LANG_JAPANESE} "登録済みの拡張機能 ID を 1 件に特定できませんでした。接続設定を選び直して上書きしますか？"

Function .onInit
    StrCpy $ExtensionID "${STORE_ID}"
    StrCpy $DeveloperMode ${BST_UNCHECKED}
    IfFileExists "$INSTDIR\boxutils-helper.json" 0 done
    InitPluginsDir
    ; Only run the executable included in this installer, never the installed copy.
    File /oname=$PLUGINSDIR\read-id.exe "boxutils-helper.exe"
    nsExec::ExecToStack '"$PLUGINSDIR\read-id.exe" --installed-extension-id "$INSTDIR\boxutils-helper.json"'
    Pop $0
    Pop $ExistingID
    StrCmp $0 "0" 0 readError
    StrCmp $ExistingID "" readError
    StrCpy $ExtensionID $ExistingID
    StrCmp $ExistingID "${STORE_ID}" done
    StrCpy $DeveloperMode ${BST_CHECKED}
    StrCpy $CustomID $ExistingID
    Goto done
    readError:
        StrCpy $ExistingID ""
        MessageBox MB_YESNO|MB_ICONEXCLAMATION|MB_DEFBUTTON2 "$(ReadError)" /SD IDNO IDYES done
        Abort
    done:
FunctionEnd

Function ExtensionPage
    ${If} $ExistingID == ""
        !insertmacro MUI_HEADER_TEXT "$(PageTitle)" "$(PageHint)"
    ${Else}
        !insertmacro MUI_HEADER_TEXT "$(PageTitle)" "$(UpdateHint)"
    ${EndIf}
    nsDialogs::Create 1018
    Pop $0
    ${If} $0 == error
        Quit
    ${EndIf}

    ${NSD_CreateFirstRadioButton} 0 0 100% 16u "$(StoreOption)"
    Pop $StoreChoice
    ${NSD_CreateLabel} 12u 17u 95% 23u "$(StoreHint)"
    Pop $0
    ${NSD_CreateAdditionalRadioButton} 0 43u 100% 20u "$(DevOption)"
    Pop $DevChoice
    ${NSD_CreateLabel} 12u 65u 95% 47u "$(IDPrompt)"
    Pop $IDHelp
    ${NSD_CreateText} 12u 114u 95% 14u "$CustomID"
    Pop $IDInput

    ${If} $DeveloperMode == ${BST_CHECKED}
        ${NSD_Check} $DevChoice
    ${Else}
        ${NSD_Check} $StoreChoice
    ${EndIf}
    ${NSD_OnClick} $StoreChoice ChoiceChanged
    ${NSD_OnClick} $DevChoice ChoiceChanged
    ${NSD_OnChange} $IDInput RememberID
    Call UpdateFields
    nsDialogs::Show
FunctionEnd

Function RememberID
    Pop $0
    ${NSD_GetText} $IDInput $CustomID
FunctionEnd

Function ChoiceChanged
    Pop $0
    Call UpdateFields
FunctionEnd

Function UpdateFields
    ${NSD_GetState} $DevChoice $DeveloperMode
    ${If} $DeveloperMode == ${BST_CHECKED}
        ShowWindow $IDHelp ${SW_SHOW}
        ShowWindow $IDInput ${SW_SHOW}
    ${Else}
        ShowWindow $IDHelp ${SW_HIDE}
        ShowWindow $IDInput ${SW_HIDE}
    ${EndIf}
FunctionEnd

Function ExtensionLeave
    StrCpy $ExtensionID "${STORE_ID}"
    ${If} $DeveloperMode != ${BST_CHECKED}
        Return
    ${EndIf}
    ${NSD_GetText} $IDInput $CustomID
    StrLen $0 $CustomID
    IntCmp $0 32 validate invalid invalid
    validate:
        IntOp $0 $0 - 1
        StrCpy $1 $CustomID 1 $0
        StrCpy $2 0
    match:
        StrCpy $3 "abcdefghijklmnop" 1 $2
        StrCmpS $1 $3 matched
        IntOp $2 $2 + 1
        IntCmp $2 16 invalid match invalid
    matched:
        IntCmp $0 0 valid invalid validate
    invalid:
        MessageBox MB_OK|MB_ICONEXCLAMATION "$(InvalidID)"
        ${NSD_SetFocus} $IDInput
        Abort
    valid:
        StrCpy $ExtensionID $CustomID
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
        ${StrRep} $2 "$2" "__EXTENSION_ID__" "$ExtensionID"
        FileWrite $1 "$2"
        IfErrors manifestError
        Goto manifestLoop
    manifestError:
        Abort "$(ManifestError)"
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
