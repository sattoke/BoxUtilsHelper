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

**更新の場合**　アンインストールせずに上書きインストールしてください。登録済みの拡張機能 ID を自動で読み取り、ストア版または「開発者向け」を選択します。そのまま「インストール」を押すと ID を引き継ぎます。変更する場合はこの画面で選び直せます。設定が壊れている場合や複数の ID がある場合は、上書き前に確認が表示されます。

**初回の Chrome ウェブストア版** なら、初期選択のまま「インストール」を押します。完了したら下の「接続確認」に進んでください。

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
| 「ファイルが展開されていません」と表示される | 表示されたパスのファイルを元のアプリで開けるか確認します。WinMerge の [CompareMSPowerPointFiles](https://manual.winmerge.org/en/Plugins.html) はデスクトップ版 PowerPoint を使用します。 |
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


### 比較環境の確認

BoxUtils の「差分」で「Helper とツールを検出」を押すと、標準のインストール先にある比較ツール、Excel、PowerPoint、LibreOffice と Helper の対応機能を確認できます。検出はインストールやプラグイン動作を保証しません。起動テストは検出した比較ツールに限定します。入力したコマンドの確認ではローカルの絶対パスにある exe の存在を調べます。前処理テストでは一時フォルダにサンプル DOCX を作成し、テキスト抽出と、LibreOffice がある場合は画像変換を試します。

### 比較用のキャッシュ

Helper は比較対象を `%LOCALAPPDATA%\BoxUtilsHelper\cache` に保存します。履歴の表示番号（V1 など）に代えて Box の版 ID（`version-<ID>`）を使います。旧フォルダは比較には再利用しません。

「差分」で原本のコピーと変換結果の件数・容量を確認できます。手動削除と保持期間による削除には旧版の V1 などのキャッシュも含まれます。自動削除は既定で無効です。7・30・90 日のいずれかを選んで適用すると、比較開始時に更新日時が指定日数より古いファイルを削除します。保存先は Windows ユーザー単位で共有されます。リンクや排他的に開けないファイルはスキップします。読み込み後にファイルを閉じるツールもあるので、手動削除の前に比較画面を閉じてください。

ダウンロードが正常に完了し、Box から提供されたサイズやチェックサムと一致してから比較ツールに渡します。チェックサムを取得できない版は比較ごとに取得します。

### Office ファイルの前処理

BoxUtils の「差分」で拡張子ごとに指定します。従来の設定では原本を渡します。`pptx`、`docx`、`xlsx` のテキストは Helper が直接抽出します。暗号化された文書や、読み込む XML が合計 64 MiB を超える文書には対応しません。

0 バイトの版は空の文書として比較できます。テキスト抽出では空のテキスト、画像変換では画像のないフォルダを渡します。「テキスト＋画像」では空の content.txt だけを作成します。白紙のスライドがある文書はページを保持します。前処理「なし」の場合は従来どおり原本を渡します。

画像変換には Program Files または Program Files (x86) 配下の `LibreOffice\program\soffice.com` を使います。文書ごとに一時プロファイルで PDF に変換し、Windows PowerShell から Windows の PDF 描画機能を呼び出します。1 文書 500 ページまで、変換の制限時間は 1 文書 2 分です。端末で PowerShell が制限されている場合は「テキスト抽出」を選択してください。

フォルダ比較では左右の同名ファイルを開いてください。比較ツールが別プロセスで結果を開く場合に備え、成功した変換結果は `%LOCALAPPDATA%\BoxUtilsHelper\cache\comparisons` に残ります。不要になった結果は比較ツールを閉じてから削除できます。

開発時は `GO111MODULE=off go test -v` を実行します。任意の実変換テストでは、文字列 Hello を含む 1 ページの sample.docx、sample.xlsx と 2 枚の sample.pptx を用意し、そのディレクトリを `BOXUTILS_OFFICE_FIXTURES` に指定します。Linux の検証では LibreOffice と pdftoppm を使用します。

### Excel の差分

BoxUtils の「差分」で `xlsx` だけのルールを作ります。いずれのモードも Microsoft Office と LibreOffice は不要です。

- 「Excel：シート別比較（値）」はシートごとに、元の行・列に保存値を配置した TSV を生成します。「Excel：シート別比較（数式）」では、式が保存されたセルに数式を表示します。数式などが実行されないよう先頭にアポストロフィを付けます。両ブックで同名シートの番号と列数をそろえて WinMerge などにフォルダを渡します。極端に離れたセルによるファイルの肥大化を防ぐため、左右の出力範囲の合計は空白を含め 67,108,864 セルまでです。
- 「Excel：セル差分レポート」は Windows の既定のブラウザでローカルの HTML を開きます。ツールのコマンドは実行しません。変更したセルの内容とファイル名を含むため、外部に共有する前に内容を確認してください。

シート名とセル番地で照合します。シートの改名は削除と追加になり、行・列の挿入後は番地がずれた部分も差分になります。日付などは保存値を表示します。数式の再計算や共有数式の展開、書式、グラフ、セル結合の比較は行いません。0 バイトの版はシートのないブックとして扱います。
