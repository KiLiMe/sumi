// Package languages is the syntax schemes the editor colors a text with:
// which names a file selects, and the tokens of one line of a scheme. It is
// pure: the colors are chosen where the line is drawn.
package languages

import (
	"path"
	"slices"
	"strings"
	"sync"
)

// Kind is what a token is, as the highlighter classifies it: the drawing
// side gives each kind the color of the scheme.
type Kind uint8

const (
	Plain Kind = iota
	Keyword
	Type
	Constant
	Function
	String
	Number
	Comment
	Operator
	Property
	Heading
	Add
	Remove
	Meta
)

// Span is one run of a line, in byte offsets, that has a kind.
type Span struct {
	Start, End int
	Kind       Kind
}

// Language is one syntax scheme: the names that select it and the words it
// colors.
type Language struct {
	Name         string
	Aliases      []string
	Extensions   []string
	Filenames    []string
	Interpreters []string
	LineComment  string
	BlockComment [2]string
	TabSize      int
	HardTabs     bool
	// Comment is the prefix ToggleLineComment adds for this scheme.
	Comment string
	// ColonIndent indents after a colon, as Python and YAML do.
	ColonIndent bool

	keywords  []string
	types     []string
	constants []string
	functions []string

	// shape marks the schemes a generic line lexer does not fit.
	shape shape
}

type shape uint8

const (
	shapeGeneric shape = iota
	shapeINI
	shapeJSON
	shapeTOML
	shapeYAML
	shapeMarkdown
	shapeCSS
	shapeMarkup
	shapeDiff
	shapePython
	shapeShell
)

var registry = sync.OnceValue(build)

func build() []*Language {
	lit := func(s string) []string { return strings.Fields(s) }
	return []*Language{
		{
			Name: "Go", Extensions: []string{".go"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 4, HardTabs: true,
			keywords:  lit("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var"),
			types:     lit("any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr"),
			constants: lit("true false nil iota"),
			functions: lit("append cap clear close complex copy delete imag len make max min new panic print println real recover"),
		},
		{
			Name: "JavaScript", Aliases: []string{"JS", "js"}, Extensions: []string{".js", ".mjs", ".cjs", ".jsx"}, Interpreters: []string{"node", "nodejs"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 2,
			keywords:  lit("async await break case catch class const continue debugger default delete do else export extends finally for from function get if import in instanceof let new of return set static super switch this throw try typeof var void while with yield as"),
			types:     lit("Array Boolean Date Error Function JSON Map Math Number Object Promise Proxy Reflect RegExp Set String Symbol WeakMap WeakSet BigInt console window document globalThis"),
			constants: lit("true false null undefined NaN Infinity"),
		},
		{
			Name: "TypeScript", Aliases: []string{"TS", "ts"}, Extensions: []string{".ts", ".mts", ".cts", ".tsx"}, Interpreters: []string{"deno", "ts-node", "tsx"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 2,
			keywords:  lit("abstract as async await break case catch class const continue declare default delete do else enum export extends finally for from function get if implements import in infer instanceof interface is keyof let module namespace new of override private protected public readonly return satisfies set static super switch this throw try type typeof var void while with yield"),
			types:     lit("any boolean never number object string symbol unknown void bigint Array Boolean Date Error Function JSON Map Math Number Object Promise Proxy Reflect RegExp Set String Symbol WeakMap WeakSet BigInt console window document"),
			constants: lit("true false null undefined NaN Infinity"),
		},
		{
			Name: "JSON", Extensions: []string{".json", ".jsonl", ".ndjson", ".jsonc", ".json5", ".webmanifest"}, Filenames: []string{".babelrc", ".eslintrc", "tsconfig.json"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, TabSize: 2, shape: shapeJSON,
			constants: lit("true false null"),
		},
		{
			Name: "Python", Aliases: []string{"py"}, Extensions: []string{".py", ".pyi", ".pyw"}, Filenames: []string{"SConstruct", "SConscript"}, Interpreters: []string{"python", "pypy"}, LineComment: "#", Comment: "#", TabSize: 4, shape: shapePython, ColonIndent: true,
			keywords:  lit("and as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield match case"),
			types:     lit("int float str bytes bool list dict set tuple object type complex frozenset bytearray range Exception"),
			constants: lit("True False None NotImplemented Ellipsis __name__ __file__"),
			functions: lit("print len open isinstance super self cls"),
		},
		{
			Name: "Rust", Extensions: []string{".rs"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 4,
			keywords:  lit("as async await break const continue crate dyn else enum extern fn for if impl in let loop match mod move mut pub ref return self Self static struct super trait type unsafe use where while yield"),
			types:     lit("bool char f32 f64 i8 i16 i32 i64 i128 isize str u8 u16 u32 u64 u128 usize String Vec Option Result Box"),
			constants: lit("true false None Some Ok Err"),
		},
		{
			Name: "C", Extensions: []string{".c", ".h"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 4,
			keywords:  lit("auto break case const continue default do else enum extern for goto if inline register restrict return sizeof static struct switch typedef union volatile while _Alignas _Alignof _Atomic _Bool _Generic _Noreturn _Static_assert _Thread_local"),
			types:     lit("char double float int long short signed unsigned void size_t ssize_t int8_t int16_t int32_t int64_t uint8_t uint16_t uint32_t uint64_t bool FILE"),
			constants: lit("NULL true false"),
		},
		{
			Name: "C++", Aliases: []string{"cpp", "cxx"}, Extensions: []string{".cpp", ".cc", ".cxx", ".hpp", ".hh", ".hxx", ".ino", ".mm", ".m"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 4,
			keywords:  lit("alignas alignof and asm auto break case catch class concept const consteval constexpr constinit continue co_await co_return co_yield decltype default delete do dynamic_cast else enum explicit export extern final finally for friend goto if inline mutable namespace new noexcept not operator or override private protected public reinterpret_cast requires return sizeof static static_assert static_cast struct switch template this thread_local throw try typedef typeid typename union using virtual volatile while xor"),
			types:     lit("char double float int long short signed unsigned void size_t wchar_t char8_t char16_t char32_t std string vector map bool"),
			constants: lit("NULL nullptr true false nil YES NO"),
		},
		{
			Name: "Java", Extensions: []string{".java"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 4,
			keywords:  lit("abstract assert break case catch class const continue default do else enum extends final finally for goto if implements import instanceof interface native new package private protected public return static strictfp super switch synchronized this throw throws transient try volatile while var record sealed permits yield"),
			types:     lit("boolean byte char double float int long short void String Object Integer"),
			constants: lit("true false null"),
		},
		{
			Name: "Kotlin", Extensions: []string{".kt", ".kts"}, Interpreters: []string{"kotlin"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 4,
			keywords:  lit("as break class continue do else for fun if in interface is object package return super this throw try typealias typeof val var when while by catch constructor delegate dynamic field file finally get import init param property receiver set setparam where actual abstract annotation companion const crossinline data enum expect external final infix inline inner internal lateinit noinline open operator out override private protected public reified sealed suspend tailrec vararg"),
			types:     lit("Any Boolean Byte Char Double Float Int Long Nothing Short String Unit"),
			constants: lit("true false null"),
		},
		{
			Name: "Scala", Extensions: []string{".scala", ".sc", ".sbt"}, Interpreters: []string{"scala"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 2,
			keywords:  lit("abstract case catch class def derives do else end enum export extends extension final finally for forSome given if implicit import inline lazy match new object opaque override package private protected return sealed super then this throw trait transparent try type using val var while with yield"),
			types:     lit("Any AnyRef AnyVal Boolean Byte Char Double Float Int Long Nothing Null Short String Unit"),
			constants: lit("true false null None Some Nil"),
		},
		{
			Name: "Swift", Extensions: []string{".swift"}, Interpreters: []string{"swift"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 4,
			keywords:  lit("associatedtype class deinit enum extension fileprivate func import init inout internal let open operator private precedencegroup protocol public rethrows static struct subscript typealias var break case catch continue default defer do else fallthrough for guard if in repeat return throw switch where while as is try await async throws some any self Self super actor nonisolated isolated mutating nonmutating override weak unowned lazy final required convenience"),
			types:     lit("Int Double Float String Bool Character Array Dictionary Set Optional Void"),
			constants: lit("true false nil"),
		},
		{
			Name: "Dart", Extensions: []string{".dart"}, Interpreters: []string{"dart"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 2,
			keywords:  lit("abstract as assert async await base break case catch class const continue covariant default deferred do else enum export extends extension external factory final finally for get hide if implements import in interface is late library mixin new on operator part required rethrow return sealed set show static super switch sync this throw try typedef var when while with yield"),
			types:     lit("bool double dynamic int num void Never Null Object String List Map Set Iterable Future FutureOr Stream Function Record Symbol Type"),
			constants: lit("true false null"),
		},
		{
			Name: "C#", Aliases: []string{"CSharp"}, Extensions: []string{".cs", ".csx"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 4,
			keywords:  lit("abstract as base break case catch checked class const continue default delegate do else enum event explicit extern finally fixed for foreach goto if implicit in interface internal is lock namespace new operator out override params private protected public readonly ref return sealed sizeof stackalloc static struct switch this throw try typeof unchecked unsafe using virtual volatile while async await var get set init record when where yield"),
			types:     lit("bool byte char decimal double float int long object sbyte short string uint ulong ushort void dynamic"),
			constants: lit("true false null"),
		},
		{
			Name: "Shell", Aliases: []string{"sh", "bash"}, Extensions: []string{".sh", ".bash", ".zsh", ".fish", ".ksh", ".command"}, Filenames: []string{".bashrc", ".zshrc", ".profile", ".bash_profile", "PKGBUILD", ".envrc"}, Interpreters: []string{"sh", "bash", "zsh", "ksh", "dash", "ash", "fish"}, LineComment: "#", Comment: "#", TabSize: 2, shape: shapeShell,
			keywords:  lit("if then else elif fi case esac for select while until do done in function time coproc return exit break continue local export declare readonly unset shift source alias eval exec set trap"),
			functions: lit("echo printf cd pwd test read mkdir rm cp mv ls cat grep sed awk find xargs sudo chmod chown curl git go bun npm"),
		},
		{
			Name: "YAML", Extensions: []string{".yaml", ".yml"}, Filenames: []string{".clang-format"}, LineComment: "#", Comment: "#", TabSize: 2, shape: shapeYAML, ColonIndent: true,
			constants: lit("true false null yes no on off True False Null ~"),
		},
		{
			Name: "TOML", Extensions: []string{".toml"}, Filenames: []string{"Cargo.lock"}, LineComment: "#", Comment: "#", TabSize: 2, shape: shapeTOML,
			constants: lit("true false"),
		},
		{
			Name: "INI", Aliases: []string{"ini", "properties"}, Extensions: []string{".ini", ".inf", ".reg", ".properties", ".editorconfig"}, Filenames: []string{".gitconfig"}, LineComment: ";", Comment: ";", TabSize: 4, shape: shapeINI,
		},
		{
			Name: "SQL", Extensions: []string{".sql"}, LineComment: "--", BlockComment: [2]string{"/*", "*/"}, Comment: "--", TabSize: 2,
			keywords:  lit("select from where and or not insert into values update set delete create table drop alter add column index view as on join left right inner outer full cross group by order having limit offset union all distinct case when then else end is null in exists between like primary key foreign references default unique check constraint begin commit rollback transaction if returning with recursive asc desc trigger function procedure replace temporary temp database schema grant revoke cascade conflict do nothing using natural explain analyze pragma vacuum"),
			types:     lit("int integer bigint smallint tinyint real float double decimal numeric text varchar char boolean bool date time timestamp blob json jsonb uuid serial"),
			constants: lit("true false null"),
		},
		{
			Name: "R", Extensions: []string{".r"}, Filenames: []string{".Rprofile"}, Interpreters: []string{"Rscript"}, LineComment: "#", Comment: "#", TabSize: 2,
			keywords: lit("break else for function if in next repeat return while TRUE FALSE NULL Inf NaN NA"),
			types:    lit("integer numeric character logical list data.frame vector"),
		},
		{
			Name: "Ruby", Extensions: []string{".rb", ".rake", ".gemspec", ".rbs"}, Filenames: []string{"Gemfile", "Rakefile", "Podfile", "Fastfile"}, Interpreters: []string{"ruby", "jruby", "truffleruby"}, LineComment: "#", Comment: "#", TabSize: 2,
			keywords:  lit("alias and begin break case class def defined? do else elsif end ensure false for if in module next nil not or redo rescue retry return self super then true undef unless until when while yield require require_relative attr_accessor attr_reader attr_writer include extend"),
			constants: lit("true false nil"),
		},
		{
			Name: "Lua", Extensions: []string{".lua"}, Interpreters: []string{"lua", "luajit"}, LineComment: "--", BlockComment: [2]string{"--[[", "]]"}, Comment: "--", TabSize: 4,
			keywords:  lit("and break do else elseif end false for function goto if in local nil not or repeat return then true until while"),
			constants: lit("true false nil"),
		},
		{
			Name: "PHP", Extensions: []string{".php"}, Interpreters: []string{"php"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 4,
			keywords:  lit("abstract and array as break callable case catch class clone const continue declare default do echo else elseif empty enddeclare endfor endforeach endif endswitch endwhile enum eval exit extends final finally fn for foreach function global goto if implements include include_once instanceof insteadof interface isset list match namespace new or print private protected public readonly require require_once return static switch throw trait try unset use var while xor yield"),
			constants: lit("true false null"),
		},
		{
			Name: "CSS", Extensions: []string{".css", ".scss", ".less", ".sass", ".pcss"}, BlockComment: [2]string{"/*", "*/"}, Comment: "", TabSize: 2, shape: shapeCSS,
		},
		{
			Name: "HTML", Extensions: []string{".html", ".htm", ".xhtml", ".vue"}, BlockComment: [2]string{"<!--", "-->"}, TabSize: 2, shape: shapeMarkup,
		},
		{
			Name: "XML", Extensions: []string{".xml", ".svg", ".plist", ".xsd", ".xsl", ".rss", ".atom", ".csproj", ".storyboard", ".xib"}, BlockComment: [2]string{"<!--", "-->"}, TabSize: 2, shape: shapeMarkup,
		},
		{
			Name: "Markdown", Aliases: []string{"md"}, Extensions: []string{".md", ".markdown", ".mdx", ".mkd"}, Filenames: []string{"README", "CHANGELOG"}, TabSize: 4, shape: shapeMarkdown,
		},
		{
			Name: "Diff", Extensions: []string{".diff", ".patch", ".rej"}, TabSize: 4, shape: shapeDiff,
		},
		{
			Name: "Dockerfile", Extensions: []string{".dockerfile"}, Filenames: []string{"Dockerfile", "Containerfile"}, LineComment: "#", Comment: "#", TabSize: 4,
			keywords: lit("FROM RUN CMD LABEL MAINTAINER EXPOSE ENV ADD COPY ENTRYPOINT VOLUME USER WORKDIR ARG ONBUILD STOPSIGNAL HEALTHCHECK SHELL AS"),
		},
		{
			Name: "Makefile", Extensions: []string{".mk", ".mak"}, Filenames: []string{"Makefile", "makefile", "GNUmakefile"}, Interpreters: []string{"make"}, LineComment: "#", Comment: "#", TabSize: 4,
			keywords: lit("include define endef override export unexport ifeq ifneq ifdef ifndef else endif .PHONY"),
		},
		{
			Name: "Protobuf", Extensions: []string{".proto"}, LineComment: "//", BlockComment: [2]string{"/*", "*/"}, Comment: "//", TabSize: 2,
			keywords:  lit("syntax package import option message enum service rpc returns repeated optional required reserved oneof map extend extensions public weak stream"),
			types:     lit("double float int32 int64 uint32 uint64 sint32 sint64 fixed32 fixed64 sfixed32 sfixed64 bool string bytes"),
			constants: lit("true false"),
		},
		{
			Name: "GraphQL", Extensions: []string{".graphql", ".gql", ".graphqls"}, LineComment: "#", Comment: "#", TabSize: 2,
			keywords: lit("query mutation subscription fragment on type interface union enum input scalar schema extend directive implement"),
		},
		{
			Name: "Zig", Extensions: []string{".zig", ".zon"}, LineComment: "//", Comment: "//", TabSize: 4,
			keywords:  lit("const var fn pub return if else while for switch break continue defer errdefer try catch and or orelse null undefined true false struct enum union error test comptime inline export extern"),
			types:     lit("i8 i16 i32 i64 i128 isize u8 u16 u32 u64 u128 usize f32 f64 bool void anytype type"),
			constants: lit("true false null undefined"),
		},
		{
			Name: "Nix", Extensions: []string{".nix"}, LineComment: "#", BlockComment: [2]string{"/*", "*/"}, Comment: "#", TabSize: 2,
			keywords:  lit("let in with rec inherit if then else assert or import builtins true false null map filter foldl attrNames attrValues derivation"),
			constants: lit("true false null"),
		},
		{
			Name: "HCL", Extensions: []string{".hcl", ".tf", ".tfvars"}, LineComment: "#", BlockComment: [2]string{"/*", "*/"}, Comment: "#", TabSize: 2,
			keywords:  lit("resource variable output module provider locals data terraform for in if else true false null"),
			constants: lit("true false null"),
		},
	}
}

// All lists the languages, sorted by name.
func All() []*Language {
	out := slices.Clone(registry())
	slices.SortFunc(out, func(a, b *Language) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// For returns the language of a file by its name, nil when sumi knows none.
func For(filename string) *Language {
	base := path.Base(strings.ReplaceAll(filename, "\\", "/"))
	ext := strings.ToLower(path.Ext(base))
	for _, l := range registry() {
		for _, f := range l.Filenames {
			if f == base {
				return l
			}
		}
	}
	for _, l := range registry() {
		for _, e := range l.Extensions {
			if strings.EqualFold(e, ext) {
				return l
			}
		}
	}
	return nil
}

// ForText returns the language of a file by its name, else by the
// interpreter its first line names.
func ForText(filename, text string) *Language {
	if l := For(filename); l != nil {
		return l
	}
	name := shebang(text)
	if name == "" {
		return nil
	}
	for _, l := range registry() {
		for _, i := range l.Interpreters {
			if i == name {
				return l
			}
		}
	}
	return nil
}

func shebang(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	if !strings.HasPrefix(line, "#!") {
		return ""
	}
	fields := strings.Fields(strings.TrimSpace(line[2:]))
	if len(fields) == 0 {
		return ""
	}
	program := path.Base(fields[0])
	if program == "env" {
		for _, arg := range fields[1:] {
			if strings.HasPrefix(arg, "-") || strings.Contains(arg, "=") {
				continue
			}
			program = path.Base(arg)
			break
		}
	}
	for i, r := range program {
		if r >= '0' && r <= '9' {
			program = program[:i]
			break
		}
	}
	return program
}

// Named returns the language named name, ignoring case and the usual
// aliases, nil when there is none.
func Named(name string) *Language {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return nil
	}
	for _, l := range registry() {
		if strings.ToLower(l.Name) == n {
			return l
		}
		for _, a := range l.Aliases {
			if strings.ToLower(a) == n {
				return l
			}
		}
	}
	return nil
}

// CommentPrefix is the line comment prefix ToggleLineComment adds to this
// scheme, "" when it has none.
func (l *Language) CommentPrefix() string {
	if l == nil {
		return ""
	}
	if l.Comment != "" {
		return l.Comment
	}
	return l.LineComment
}

// Complete returns the shortest matching continuation from the syntax table.
func (l *Language) Complete(prefix string) string {
	best := ""
	for _, words := range [][]string{l.keywords, l.types, l.functions, l.constants} {
		for _, word := range words {
			if suffix, ok := strings.CutPrefix(word, prefix); ok && suffix != "" && (best == "" || len(suffix) < len(best)) {
				best = suffix
			}
		}
	}
	return best
}
