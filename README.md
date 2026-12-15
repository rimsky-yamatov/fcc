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
| `-c` | ELF オブジェクトを出力 (Linux。他の C コードとリンク可能) |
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

* **C ABI 互換**: すべての関数がターゲット標準の呼び出し規約に従います。
  * Linux / macOS: System V AMD64 (整数 6 レジスタ + xmm0-7、構造体はクラス分類してレジスタ/メモリ渡し、
    `al` に使用 xmm 数、レジスタ退避領域つきの `va_list`、浮動小数点の戻り値は xmm0、
    16 バイト以下の構造体は rax/rdx/xmm0/xmm1 で返却)
  * Windows: Microsoft x64 (rcx/rdx/r8/r9 と xmm0-3、シャドウ領域、1/2/4/8 バイト以外の構造体は
    コピーへのポインタ渡し、`rsi`/`rdi` を保存)
  * `__import_dll` の関数も同じ規約で IAT 経由に呼びます。
* `-c` で ELF の再配置可能オブジェクトを出力でき (Linux)、gcc でコンパイルしたコードと相互にリンクして
  呼び出せます (`tests/interop` で双方向を検証)。
* 全仮想レジスタをスタックに置く素朴なコード生成で、最適化パスは存在しません。
* 浮動小数点値は IR 上ではビットパターンとして 64 ビットレジスタに載り、演算の間だけ xmm0/xmm1 に移します。
* `long` は全ターゲットで 64 ビット (LP64)。

## 対応している言語機能

C99 のほぼ全体に加え、次を扱えます。

* `float` / `double` (SSE。`long double` は `double` と同じ扱い)、浮動小数点の定数畳み込み
* ビットフィールド (GCC 互換のレイアウト)、`#pragma pack`、`__attribute__((packed))`
* ローカルの可変長配列 (最外次元のみ可変。領域は関数を抜けるまで解放されない)
* 複合リテラル、指示付き初期化、匿名 struct/union
* GNU 拡張: 文式 `({ ... })`、`typeof`、`case a ... b:`、`__func__`
* `__COUNTER__` / `__DATE__` / `__TIME__`

標準ライブラリ (`lib/` のヘッダ): `assert`, `ctype`, `errno`, `float`, `limits`, `math`, `setjmp`,
`stdarg`, `stdbool`, `stddef`, `stdint`, `stdio` (printf / scanf 系、ファイル入出力、`%f %e %g`),
`stdlib`, `string`, `time`。

## 制限

* ターゲットは x86-64 のみ (macOS の arm64 や Linux/Windows の arm64 向けコード生成は非対応)。
* `_Complex` とインラインアセンブラ (`asm`) は未対応
  (アセンブラ相当は `__builtin_emit` で生バイトを埋め込めます)。
* オブジェクト出力 (`-c`) は Linux (ELF) のみ。Windows の COFF / macOS の Mach-O オブジェクトは未対応。
* 可変引数の `va_arg` は、System V では「整数のみ」または「double 1 個」の 16 バイト以下の構造体までです。
* 可変長配列は最外次元のみ、typedef・構造体メンバ・仮引数には使えません。
* Windows / macOS 向け出力は CI の実機ランナーで検証する構成ですが、ローカルでは構造検証までです。

## テスト

```sh
go test ./...
```
