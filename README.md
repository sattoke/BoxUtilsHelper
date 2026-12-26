# BoxUtilsHelper

[BoxUtils](https://github.com/sattoke/BoxUtils) と Windows をつなぐ補助ソフトです。Box で開いているファイルをデスクトップアプリで開いたり、2 つのバージョンを比較したりできます。

**[Windows x64 版を入手](https://github.com/sattoke/BoxUtilsHelper/releases/latest)** · [Chrome に BoxUtils を追加](https://chrome.google.com/webstore/detail/boxutils/gagpkhipmdbjnflmcfjjchoielldogmm)

## Helper が必要な操作

| やりたいこと | 用意するもの |
| --- | --- |
| Box の URL をコピーする | BoxUtils のみ |
| Box Drive のパスをコピーする | BoxUtils ＋ Box API 接続 |
| クリップボードのローカルパスを開く | BoxUtils ＋ Helper |
| Box のページから Windows で開く | BoxUtils ＋ Helper ＋ Box API 接続 ＋ [Box Drive](https://www.box.com/ja-jp/drive) |
| バージョンの差分を見る | BoxUtils ＋ Helper ＋ Box API 接続 ＋ 比較ツール |

**URL やパスをコピーするだけなら、通常は Helper のインストールは不要です。**

## インストール方法

1. Chrome に [BoxUtils](https://chrome.google.com/webstore/detail/boxutils/gagpkhipmdbjnflmcfjjchoielldogmm) を追加します。
2. [リリースページ](https://github.com/sattoke/BoxUtilsHelper/releases) から `BoxUtilsHelper-x.y.z-x64-Setup.exe` をダウンロードします。`x.y.z` はバージョン番号です。
3. Windows で実行し、ライセンスを確認します。次の画面では **Chrome 拡張機能を入れた方法** に合わせて選びます。

![ストア版は ID 入力不要。展開した拡張機能は「開発者向け」で ID を入力。インストール後はどちらも BoxUtils で接続を確認します。](docs/install.svg)

**Chrome ウェブストア版** なら、初期選択のまま「インストール」を押します。完了したら下の「接続確認」に進んでください。

> **旧版を使う場合**　ファイル名が `Install-x.y.z.x86_64.exe` の旧版では、拡張機能 ID の入力欄が最初から表示されます。ストア版は既定値のまま、展開した拡張機能は自分の ID に変更して進めます。

<details>
<summary>開発者向け ｜ 展開した拡張機能の ID を登録する</summary>

1. インストーラーで「開発者向け」を選びます。
2. BoxUtils の「オプション」→「セットアップ」→「BoxUtilsHelper」で拡張機能 ID をコピーします。`chrome://extensions/` でデベロッパー モードを有効にしても確認できます。
3. **ID だけ**（半角小文字 a～p の 32 文字）を貼り付け、「インストール」を押します。

指定した ID の拡張機能だけが接続できます。ID を切り替える場合はインストーラーを再実行します。

</details>

## 接続確認

Chrome で **BoxUtils → オプション → セットアップ → BoxUtilsHelper → 接続を確認** の順に進みます。Helper 0.5.0 以降ではバージョンと検出候補が表示されます。

| 表示・状況 | 次にすること |
| --- | --- |
| 接続済み・バージョン表示あり | ポップアップから「フォルダを開く」などを試します。Helper の直接起動は不要です。 |
| 接続できない | 拡張機能の入手方法とインストーラーの選択を確認します。独自の ID を使う場合は登録し直します。 |
| 更新を求められる | 新しいインストーラーを実行し、再度「接続を確認」を押します。 |
| Box Drive の候補が違う | 「パスのコピー」でルートフォルダを指定して保存します。 |
| 比較ツールの候補が違う | 「差分」でコマンドを指定して保存します。検出した候補を使う場合も反映後に保存します。 |

<details>
<summary>自動検出で確認する場所</summary>

- **Box Drive**　Windows の `CustomBoxLocation` またはユーザープロファイル配下の `Box` フォルダを探します。フォルダが存在しても、同期中とは限りません。
- **比較ツール**　Program Files 配下で WinMerge、Beyond Compare 5、Beyond Compare 4、KDiff3 の順に探します。
- **接続確認**　Native Messaging の `getStatus` でバージョン、対応機能、検出候補を取得します。ファイルや比較ツールは開きません。

</details>

## インストール先と削除方法

インストール先は `%LOCALAPPDATA%\BoxUtilsHelper` です。インストーラーは Windows の表示言語に応じて日本語または英語で表示されます。

削除するには、Windows の「設定」→「アプリ」→「インストールされているアプリ」で BoxUtilsHelper を選び、「アンインストール」を押します。コントロールパネルの「プログラムのアンインストール」またはインストール先の `Uninstall.exe` も使えます。

## 開発者向けビルド

Linux、WSL、Dev Container などで Go、GNU Make、sed、NSIS を用意します。`makensis` を PATH に追加するか、`MAKENSIS` で場所を指定してください。

```sh
git clone https://github.com/sattoke/BoxUtilsHelper.git
cd BoxUtilsHelper
GO111MODULE=off go test -v
make
```

[ソース](https://github.com/sattoke/BoxUtilsHelper) を「Code」→「Download ZIP」で入手した場合は、展開したディレクトリでテストとビルドを実行します。出力は `BoxUtilsHelper-x.y.z-x64-Setup.exe` です。
