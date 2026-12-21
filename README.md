# Aperture TTS

A Go project for text-to-speech inspired by characters from the Portal series,
including GLaDOS, Wheatley, and Cave Johnson. The planned languages are Spanish
and English.

The speech engine, voices, and language support have not been implemented yet.

## Development

Install the Git hooks with an existing `pre-commit` installation:

```sh
pre-commit install --install-hooks
```

The hooks format Markdown and YAML, check YAML and Markdown, and validate commit
messages using Conventional Commits. Run all file checks with:

```sh
pre-commit run --all-files
```

Example commit message: `feat: add speech synthesis`.
