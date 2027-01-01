# Reference

Timbre draws code in color as an SVG, for a page that can't color the language itself, such as a README on GitHub.

## Commands

| Command | What it does |
| --- | --- |
| `timbre draw` | writes every picture that `timbre.json` in the current folder names, and its new address into `README.md` |
| `timbre check` | writes nothing, and exits 1 when a picture is not what its code draws, or `README.md` shows it by an old address |
| `timbre --version`, `-v` | prints the version |
| `timbre help`, `--help` | prints the usage page |

Exit status 2 means that a file could not be read or written, or that `timbre.json` is wrong. The reason is on stderr, with what to do about it.

## timbre.json

```json
{
  "version": 1,
  "theme": "github-dark",
  "grammars": { "roleplay": "grammars/roleplay.tmLanguage.json" },
  "pictures": [
    {
      "file": "assets/example.svg",
      "title": "A note only its owner can rename, in Roleplay",
      "code": "README.md",
      "language": "roleplay"
    }
  ]
}
```

| Key | What it holds |
| --- | --- |
| `version` | 1 |
| `theme` | the name of a theme that comes with Shiki, or the path of a VS Code theme that ends in `.json`, without comments in it. Without it, `one-dark-pro` on a darker background, `#181c20` |
| `grammars` | the project's own languages: a name, and the path of its TextMate grammar. One with the name of a language timbre knows takes its place |
| `pictures` | one entry for each SVG |
| `file` | where the SVG goes, in a folder that exists |
| `title` | what a screen reader says, and what shows when a mouse rests on the picture |
| `code` | the file that holds the code. In a `.md` file it is the first code block in `language` |
| `block` | for a `.md` file, which of the blocks in `language` it is, from 1 |
| `language` | a name from `grammars`, or a language that comes with Shiki, such as `go` |

Every path starts at the folder of `timbre.json`, stays in it and goes through no link. A key that isn't listed here is refused.

## What it keeps

The engine that reads grammars is the same in every project, and takes 0.1 to 0.2 s to make.
Timbre keeps it in `timbre` in the system's cache folder, `~/.cache` on Linux, `~/Library/Caches` on macOS and `%LocalAppData%` on Windows.
Delete it whenever you like. Where nothing can be written, timbre makes it on each run.

## A grammar

A [TextMate grammar](https://macromates.com/manual/en/language_grammars) is one JSON file that says which words of a language are keywords, names, texts and so on.
Shiki, VS Code and GitHub read the same file, so a language needs only one.
Timbre knows no language by itself: those it comes with are Shiki's grammars, and a project's own stands in the project.

## The look

The letters are JetBrains Mono, drawn as shapes. An SVG in a README can't load a font, so it looks the same on every computer.

No two letters are joined: `==` and `!=` stay two signs each.

The code stands on the background of the theme you name, so one picture reads on a light and on a dark page.

A picture is as wide as its longest line, and gets smaller on a narrower page. Lines of up to 45 characters stay large enough on a phone.

A tab reaches to the next fourth column. Every letter has the same weight, also where a theme asks for bold or italic.

A character JetBrains Mono lacks, such as an emoji, is refused by name.

## A changed picture

GitHub and browsers keep a picture for some minutes, so a changed one can look old.
Write `?v=` behind its address in `README.md`, as in `assets/example.svg?v=`. `timbre draw` puts a mark of the picture's content there, and a changed picture has an address nobody has kept.
An address without `?v=` stays as it is.

## Text to copy

Nobody can copy code from a picture. Keep the code in the README too, folded away under it:

````md
<img src="assets/example.svg?v=" alt="A note only its owner can rename, in Roleplay">

<details>
<summary>The same code as text</summary>

```roleplay
table Note
```

</details>
````

With `code` set to `README.md`, the picture is drawn from that very block, and `timbre check` in the project's checks keeps the two alike.
