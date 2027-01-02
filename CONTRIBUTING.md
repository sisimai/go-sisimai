CONTRIBUTING TO SISIMAI
===================================================================================================
This document outlines the basic guidelines for Sisimai users when submitting Pull Requests or opening
Issues. Core developers also follow these guidelines, though exceptions may exist for core maintenance
tasks.

A. Core Development Policy
---------------------------------------------------------------------------------------------------
Sisimai prioritises **bug fixes and stability/robustness improvements** above all else. Secondary
priorities include supporting unparseable bounce emails, correcting inaccurate parsing results, and
supporting unknown MTAs.

### Performance Optimisations, Efficiency & New Features
Performance optimisations and efficiency improvements exist primarily as internal **bonsai** tasks
for the maintainers; increasing execution speed is not the primary objective of the project.
Furthermore, new features are rarely added unless deemed necessary by the developers as experimental
features. If proven useful, they may be integrated into the main branch (`5-stable`).

Therefore, performance enhancements, optimisations, and new features are, as a rule, handled directly
by the core development team.

B. Multi-Language Repositories
---------------------------------------------------------------------------------------------------
[Sisimai](https://libsisimai.org/) is implemented across three languages:
[Perl](https://github.com/sisimai/p5-sisimai), [Ruby](https://github.com/sisimai/rb-sisimai), and
[Go](https://github.com/sisimai/go-sisimai).
All three implementations are designed to produce identical decoding results.

Since Summer 2025, the [Go version](https://github.com/sisimai/go-sisimai) serves as the primary
(upstream) implementation due to its parsing precision, code robustness, and strictness.
The [Perl](https://github.com/sisimai/p5-sisimai) and [Ruby](https://github.com/sisimai/rb-sisimai)
versions are positioned as ports of the Go codebase.

* For overall development status, bug tracking, and feature discussions across Sisimai, please refer
  to the [Go version Issues](https://github.com/sisimai/go-sisimai/issues).
* For language-specific bug reports, please open an issue in the respective language repository.

C. Vulnerabillities
---------------------------------------------------------------------------------------------------
If you discover a security vulnerability, please report it via the Security and quality tab in the
respective repository:
* [Go version](https://github.com/sisimai/go-sisimai/security)
* [Perl version](https://github.com/sisimai/p5-sisimai/security)
* [Ruby version](https://github.com/sisimai/rb-sisimai/security)

D. Bug Reports & Bounce Mail Samples
---------------------------------------------------------------------------------------------------
If Sisimai fails to decode a bounce email or produces incorrect results, please open an Issue on
GitHub. Please include a bounce email sample containing sufficient information (everything except
the original message body) so that the core team can reproduce the issue.

When providing samples, please anonymise sensitive data (email addresses, IP addresses, hostnames)
while preserving the structural integrity of the message:

### Email Addresses
* Anonymise local-parts so individual users cannot be identified.
* Anonymise domain-parts so organisations cannot be identified.
  * Exception: Please retain major public email service domains (e.g., Gmail, Outlook) whenever possible.
* Ensure anonymisation preserves the formatting in headers such as `From:`, `To:`, `Received:`, etc.

### Hostnames
* Anonymise hostnames in Received: headers and other fields without breaking their structure.
* Exception: Retain hostnames containing major email service domains (e.g., Gmail, Outlook) where possible.

### IP Addresses
Replace IP addresses using reserved documentation IP blocks specified in 
[RFC 5737:IPv4 Address Blocks Reserved for Documentation](https://www.rfc-editor.org/info/rfc5737/)
or [RFC 9637: Expanding the IPv6 Documentation Space](https://www.rfc-editor.org/info/rfc9637/),
ensuring the structure of the IP address remains intact.

### Commercial Support (Direct Contact)
Users with a commercial support contract under an NDA may contact the maintainers directly.

E. Non-Bug Issues & Contributions
---------------------------------------------------------------------------------------------------
### Issues Labelled help wanted
If you have information regarding issues labelled `help wanted`, we welcome your input!

### Identifying Unknown MTAs
Sisimai includes several parsing modules for MTAs whose exact names are unknown (implemented as
`lhost/via-x*.go` in Go, and `Sisimai::Lhost::X*` in Perl/Ruby). Samples for these are located in
[sisimai/set-of-emails](https://github.com/sisimai/set-of-emails/tree/master/maildir/bsd) as
`lhost-x*.eml`. If you recognise the specific MTA that generated any of these bounces, please let
us know!

F. Pull Request Guidelines
---------------------------------------------------------------------------------------------------
Sisimai is maintained as three independent language implementations that yield identical outputs.
Any fix or feature accepted in one language must be ported to the other two.

### Keep PRs Small and Focused
Please keep Pull Requests as small and atomic as possible. Large Pull Requests addressing multiple
unrelated issues will not be accepted.

### Code Style Alignment
There are no strict formatting rules, but merged code may be modified by maintainers (including
variable names and comments) to match the surrounding codebase after merging.

### Testing
Submitting tests with a PR is not mandatory. Note that if a PR causes failures in private maintainer-only
test suites, it may not be merged.

### Licence Terms
By submitting a Pull Request, you agree that your contributions will be licensed under the same licence
that covers the Sisimai project.



CONTRIBUTING TO SISIMAI(日本語)
===================================================================================================
SisimaiユーザーさんによるPull RequestやIssueの起票にあたっての基本的方針です。開発者自身もこの方針に
従うものの開発者なので例外が存在ます。

A. 開発の基本方針
---------------------------------------------------------------------------------------------------
Sisimaiはバグの修正と堅牢性の向上を最優先に開発しています。次いで解析できないバウンスメールの対応と
正しくない解析結果の是正と未知のMTA対応が優先されます。

### 高速化や効率化および新機能の実装
高速化や効率化は開発者の盆栽的なタスクとして存在し、実行速度を上げることが第一の目的ではありません。
また新機能は滅多に増やすつもりはありませんが開発者が必要になった際に実験的なものとして実装し有用で
あれば正式な機能として本体(`5-stable`ブランチ)に統合されます。

よって、これらは原則として開発チームが担当します。

B. 三言語のリポジトリ
---------------------------------------------------------------------------------------------------
現在の[Sisimai](https://libsisimai.org/ja/)には[Perl版](https://github.com/sisimai/p5-sisimai)と
[Ruby版](https://github.com/sisimai/rb-sisimai)と[Go版](https://github.com/sisimai/go-sisimai)が
あり、どれを使っても同じ結果が得られるように実装されています。開発体制は2025年の夏から解析精度や
コードの堅牢さと厳格さを理由に[Go版](https://github.com/sisimai/go-sisimai)を原本としていて、
[Perl版](https://github.com/sisimai/p5-sisimai)と[Ruby版](https://github.com/sisimai/rb-sisimai)
は移植版という位置づけになっています。よって[Sisimai](https://github.com/sisimai)全体のバグや機能
追加などの開発状況は[Go版のIssues](https://github.com/sisimai/go-sisimai/issues)を参照してください。
バグ報告については、それぞれお使いの言語版リポジトリのIssuesに書いてください。

C. 脆弱性を見つけた場合
---------------------------------------------------------------------------------------------------
脆弱性は各言語のリポジトリにあるSecurity and qualityからお知らせください
* [Go版](https://github.com/sisimai/go-sisimai/security)
* [Perl版](https://github.com/sisimai/p5-sisimai/security)
* [Ruby版](https://github.com/sisimai/rb-sisimai/security)

D. バグ報告とサンプル提供
---------------------------------------------------------------------------------------------------
シシマイで解析が出来ない、解析結果が正しくないなど、バウンスメールそのものに関係する問題はGitHubの
Issueに起票してください。その際、開発側でも再現できるだけの充分な情報(元メールの本文パートを除く全て)
を持つバウンスメールのサンプルを含めてください。

サンプルに含まれるメールアドレスやIPアドレス、ホスト名などは以下の点に留意して匿名化をしてください。
匿名化は必須ではありませんが不用意な情報漏洩を防ぐ為にも匿名化に留意してください。
 
### メールアドレス
* ローカルパートは個人を特定できないように匿名化してください
* ドメインパートは組織を特定できないように匿名化してください
  * ただしGmailやOutlookなど著名なメールサービスのドメインはなるべく匿名化しないで残してください
* メールアドレスが含まれる`From:`, `To:`, `Received:`など構造を壊さないように匿名化してください

### ホスト名
* `Received:`ヘッダーなどのホスト名は構造が壊れない程度に匿名化してください
* ただしGmailやOutlookなど著名なメールサービスのドメインを含むホスト名はなるべく匿名化せず残してください

### IPアドレス
IPアドレスは[RFC 5737:IPv4 Address Blocks Reserved for Documentation](https://www.rfc-editor.org/info/rfc5737/)
または[RFC 9637: Expanding the IPv6 Documentation Space](https://www.rfc-editor.org/info/rfc9637/)
に示される文書用IPアドレスに、IPアドレスの構造を壊さないように置き換えてください。

### 個別連絡
機密保持契約を締結している商用サポートご契約のユーザーさんは開発担当者へ直接連絡をしていただけます。

E. バグ以外の起票
---------------------------------------------------------------------------------------------------
### help wanted
`help wanted`ラベルのついているIssueについて情報があればご提供ください。

### バウンスメールを生成したMTAの名称が不明なもの
また明示的にIssueとして存在しませんが、解析モジュールのうちMTAの名称が不明なものが幾つかあり、Go版
では`lhost/via-x*.go`として、Perl版とRuby版では`Sisimai::Lhost::X*`として実装されています。サンプル
を格納したリポジトリ[sisimai/set-of-emails](https://github.com/sisimai/set-of-emails/tree/master/maildir/bsd)
には`lhost-x*.eml`という名前でバウンスメールのサンプルを置いていますが、具体的に生成したMTAの名称を
ご存知であれば情報を提供してください。

F. Pull Requestの作成ルール
---------------------------------------------------------------------------------------------------
SisimaiはGoとPerlとRubyの三言語でそれぞれ同じ結果を出力する独立した実装です。いずれかで実装をした
修正や機能は他の二言語へ移植をするので、Pull Requestは可能な限り細い単位で作ってください。複数課題
を解決する大きなPull Requestは受領されません。

### コードの見た目
厳格なルールは無いのですが、Pull Requestで頂いたブランチは変数名やコメントも含め、マージしたあとで
周辺のコードと合わせた形に改変することがあります。

### テスト
Pull Requestにテストの実装は必須ではありません。また公開リポジトリには存在しない開発者のみが実行する
テストで致命的な失敗が発生した場合、当該コードはマージされない可能性があります。

### ライセンスについて
提出されたPull Requestのコードは、本プロジェクトのライセンス(二条項BSDライセンス)に基づいて
提供されたものとみなされます。

