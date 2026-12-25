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

Chrome 拡張機能 [BoxUtils](https://github.com/sattoke/BoxUtils) を先にインストールする。
Windows で `BoxUtilsHelper-x.y.z-x64-Setup.exe` を実行し、ライセンスを確認する。
インストーラーは Windows の表示言語に応じて日本語または英語で表示される。インストール先は `%LOCALAPPDATA%\BoxUtilsHelper`。

## Chrome ウェブストア版を使う場合

「Chrome ウェブストアからインストールした方」が選ばれているので、そのまま「インストール」を押す。拡張機能 ID の入力は不要。

## 展開した拡張機能を使う場合（開発者向け）

1. 「開発者向け」を選ぶと、拡張機能 ID の入力欄が表示される。
1. 接続したい BoxUtils の「オプション」→「セットアップ」→「BoxUtilsHelper」で拡張機能 ID をコピーする。`chrome://extensions/` でデベロッパー モードを有効にしても確認できる。
1. ID（半角小文字 a～p の 32 文字）だけを貼り付けて「インストール」を押す。接続を許可するのは指定した ID の拡張機能だけなので、別の ID に切り替えるときはインストーラーを再実行する。

どちらの場合も、完了したら BoxUtils の「セットアップ」で「接続を確認」を押す。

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
