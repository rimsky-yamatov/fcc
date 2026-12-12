# fcc — fast C compiler

fcc は Go で書かれた 64 ビット専用の C コンパイラです。
ソースを字句解析・前処理・構文解析し、線形の中間言語 (IR) に落とし、
**最適化を一切行わず** そのまま x86-64 機械語にして、リンカを使わずに
ELF / PE (PE32+) / Mach-O の実行ファイルを直接書き出します。
ベアメタル向けのフラットバイナリも出力できます。

```
C ソース → 前処理 → 構文解析(型付き AST) → IR → x86-64 → ELF / PE / Mach-O / bin
```

## ビルドと使い方

```sh
go build -o bin/fcc ./cmd/fcc
./bin/fcc hello.c -o hello && ./hello
./bin/fcc --target=windows hello.c -o hello.exe
./bin/fcc --target=darwin  hello.c -o hello
./bin/fcc -S hello.c          # IR をテキストで出力
```

| オプション | 意味 |
| --- | --- |
| `-o FILE` | 出力ファイル |
| `-I DIR` / `-D NAME[=V]` | インクルードパス / マクロ定義 |
| `-S` | IR をテキスト出力 |
| `--target=linux\|windows\|darwin` | ターゲット OS (既定はホスト) |
| `--format=elf\|pe\|macho\|bin` | 出力形式 (既定はターゲットのネイティブ形式) |
| `-ffreestanding` | ベアメタル: 起動コードも OS 層も付けない |
| `-e SYMBOL` | エントリ関数 (freestanding の既定は `_start`) |
| `-Ttext ADDR` | ロードアドレス (ELF / bin) |
| `-B DIR` | 組み込みライブラリの代わりに `DIR/lib`, `DIR/include` を使う |

## 標準ライブラリの配置

* `lib/` … ヘッダ (`stdio.h`, `string.h`, …)
* `include/` … その本体 (`stdio.c`, `string.c`, …。C で書かれ、fcc 自身が一緒にコンパイルする)

`#include <X.h>` されたヘッダに対応する `include/X.c` だけが、ユーザのコードと同じ
翻訳単位群としてコンパイルされます (弱シンボル扱いなので、同名の関数はユーザ側が優先)。
OS 依存部は `include/fcc_sys.c` に集約されています (Linux / macOS は syscall、
Windows は kernel32 を `__import_dll("kernel32.dll")` で呼び出し)。
両ディレクトリは `go:embed` で実行ファイルに埋め込まれるので、`fcc` 単体で動きます。

## ベアメタル

```sh
fcc -ffreestanding -Ttext 0x100000 --format=bin -e _start kernel.c -o kernel.bin
```

* 起動コード・OS 層なし。エントリ関数が先頭に置かれるので、フラットバイナリは先頭から実行できます。
* `string.h` / `ctype.h` は OS 非依存なので freestanding でも使えます。
* 組み込み関数: `__builtin_inb/inw/inl`, `__builtin_outb/outw/outl`, `__builtin_hlt/cli/sti`,
  `__builtin_trap`, `__builtin_setsp(p)`, `__builtin_emit(byte)` (生バイト), `__builtin_syscall(n, ...)`。
* `examples/baremetal/serial.c` に COM1 へ出力する例があります。

## 実装メモ

* 呼び出し規約 (内部): 引数はすべて 8 バイトスロットでスタックに右から積む。戻り値は rax、
  構造体は隠しポインタ。可変長引数は `va_list = char *` で素直に扱える。
* インポート関数 (`__import_dll`) は Microsoft x64 規約で IAT 経由に呼ぶ。
* 全仮想レジスタをスタックに置く素朴なコード生成で、最適化パスは存在しません。
* `long` は全ターゲットで 64 ビット (LP64)。

## 制限

* 浮動小数点 (`float` / `double`)、ビットフィールド、VLA、複素数は未対応。
* ターゲットは x86-64 のみ (macOS の arm64 は非対応)。
* Windows / macOS 向け出力は生成と構造検証のみで、実機での実行は未確認です。

## テスト

```sh
go test ./...
```
