# BoxUtilsHelper
BoxUtilsHelper はChrome拡張機能 BoxUtils ( [chrome ウェブストア](https://chrome.google.com/webstore/detail/boxutils/gagpkhipmdbjnflmcfjjchoielldogmm) 、 [GitHub](https://github.com/sattoke/BoxUtils) ) と連動して動作する補助ソフトである。
BoxUtilsから直接ローカルのOS上でフォルダやファイルを開く機能を使うときに必要となる。

# インストーラーの入手方法
GitHubからインストーラーのバイナリファイルを入手する方法と、GitHubにあるコードからインストーラーを作成する方法の2種類がある。
後者は開発者向けの方法のため、通常はバイナリファイルを入手すること(インストールが簡単)。

## GitHubからインストーラーのバイナリファイルを入手する場合 (一般利用者向け：通常はこちらを利用すること)
[GitHubのBoxUtilsHelperのリリースページ](https://github.com/sattoke/BoxUtilsHelper/releases) から最新のリリースに含まれる `BoxUtilsHelper-x.y.z-x64-Setup.exe` をダウンロードする。 ( `x.y.z` はバージョン番号 )

## GitHubにあるコードからインストーラーを作成する場合 (開発者向け)

- 前提条件
  - GNU Make と sed が利用できること（Linux、WSL、Dev Container など）
  - NSIS の makensis が PATH にあること（別の場所にある場合は MAKENSIS で指定）
  - goがインストールされていること

1. https://github.com/sattoke/BoxUtilsHelper をgitでcloneするか、当該URLの「Code」ボタンをクリックすると出てくる「Download ZIP」でダウンロードし、ZIPを適当なところに展開する。

    ```sh
    $ git clone git@github.com:sattoke/BoxUtilsHelper.git
    ```

1. リポジトリのトップディレクトリで `make` を実行するとインストーラー (`BoxUtilsHelper-x.y.z-x64-Setup.exe`) が作成される。

    ```sh
    $ cd BoxUtilsHelper
    $ make
    ```

# インストール方法
BoxUtilsHelperをインストールする前にChrome拡張機能 [BoxUtils](https://github.com/sattoke/BoxUtils) をインストールしておくこと。
このBoxUtilsのインストール方法に応じて、BoxUtilsHelperのインストール手順が異なるため、
「BoxUtilsをchrome ウェブストアからインストールした場合」と「BoxUtilsをchrome ウェブストア以外(GitHub)からインストールした場合」の適切な方に従ってインストールすること。
いずれの方法でインストールした場合でも、インストール先は `%LOCALAPPDATA%\BoxUtilsHelper` となる。

## BoxUtilsをchrome ウェブストアからインストールした場合 (一般利用者向け：通常はこちらを利用すること)
1. インストーラー (`BoxUtilsHelper-x.y.z-x64-Setup.exe`) を実行
1. 拡張機能のIDの入力を求められる画面ではデフォルトの値 (`gagpkhipmdbjnflmcfjjchoielldogmm`) のままとし、後はインストーラの指示通りに進めればよい。

## BoxUtilsをchrome ウェブストア以外(GitHub)からインストールした場合 (開発者向け)
1. Chromeのアドレスバーに `chrome://extensions/` と入力するか、Chromeのメニュー（ケバブメニュー）から、「設定」→「拡張機能」と選択することで拡張機能の管理画面を開く
1. 拡張機能一覧からBoxUtilsを探し、そこの `ID` 欄に記載されている拡張機能のID(英字32桁)をメモする。
1. BoxUtilsHelperのインストーラー (`BoxUtilsHelper-x.y.z-x64-Setup.exe`) を実行する。
1. 拡張機能のIDの入力を求められるためメモした拡張機能のIDを入力して、後はインストーラの指示通りに進める。


# 使用方法
BoxUtilsのポップアップメニューからフォルダやファイルを開くアイコンをクリックするとBoxUtilsHelperが呼び出されてBoxDrive経由でフォルダやファイルが開かれる(BoxUtilsHelperの実行ファイルなどを直接実行することはない)。


# アンインストール方法
アンインストールには下記のいずれかを実施する。

- BoxUtilsHelperのインストール先( `%LOCALAPPDATA%\BoxUtilsHelper` )にある Uninstall.exe を実行する。
- Windowsで「設定」→「アプリ」→「インストールされているアプリ」と辿り (もしくは「ファイル名を指定して実行」で `ms-settings:appsfeatures` を実行) 、BoxUtilsHelperをアンインストール
- Windowsで「コントロールパネル」→「プログラムのアンインストール」と辿り (もしくは「ファイル名を指定して実行」で `appwiz.cpl` を実行) 、BoxUtilsHelperからアンインストール
(

## 接続確認と自動検出

0.5.0 以降では BoxUtils の「セットアップ」から「接続を確認」を実行できる。Native Messaging の `getStatus` はバージョン、対応機能、Box Drive と比較ツールの候補を返す。ファイルを開いたり、比較ツールを起動したりする操作は行わない。

Box Drive は CustomBoxLocation またはユーザープロファイル配下の Box フォルダを確認する。フォルダの存在だけでは同期状態は判定できない。比較ツールは Program Files 配下の WinMerge、Beyond Compare 5 / 4、KDiff3 の順で検索する。候補が異なる場合は拡張機能で手動指定する。

検出処理のテストはリポジトリ直下で `GO111MODULE=off go test -v` を実行する。
