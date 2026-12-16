{% set page_title = "Command line - Merodi" %}
{% set description = "Every Merodi command and option." %}
{% include "head.md" %}
{% raw %}

# Command line

```
merodi <command> [args] [options]
```

Running `merodi` with no command or with `-h` prints the help text. An unknown command, unknown option or extra argument is an error with exit status 1.

## Commands

| Command              | What it does                                           |
|----------------------|--------------------------------------------------------|
| `init`, `new`        | Create a new project                                   |
| `build`              | Build the site                                         |
| `watch`              | Watch for changes and run your hooks                   |
| `clean`              | Remove the build output                                |
| `hook <name> [args]` | Run a hook                                             |
| `version`            | Show the version                                       |

## Options

| Option          | Meaning                                                      |
|-----------------|--------------------------------------------------------------|
| `-C <dir>`      | Project folder. The default is the current folder.           |
| `--release`     | Use release mode. The default is draft.                      |
| `-h`, `--help`  | Show help                                                    |
| `-v`, `--version` | Show the version                                           |

Options can go anywhere in the command line.

## init

```sh
merodi init -C blog
```

Creates `config.toml` and the `src/md`, `src/templates` and `src/plugins` folders, with a starter page, template and plugin. The folder is created if it is missing. Fails if `config.toml` is already there. Other files that already exist are kept, not overwritten. See [Quick start](quickstart.html).

## build

```sh
merodi build
merodi build --release
merodi build -C blog --release
```

Builds every file under the `markdown` folder into `draft_dest`, or into `release_dest` with `--release`. Runs your plugins and hooks. A page that fails is reported and the build goes on, then exits with status 1. See [Build and hooks](hooks.html).

## watch

```sh
merodi watch
```

Runs until you stop it with Ctrl-C. It calls the `on_start_watching` and `on_file_changed` hooks. It does not build by itself, your hook starts the build. With `merodi.watch.http` it also starts a [live reload server](hooks.html#live-reload). See [Watching](hooks.html#watching).

## clean

```sh
merodi clean
merodi clean --release
```

Deletes the draft output folder, or the release one with `--release`. Plugins are not loaded for `clean`.

## hook

```sh
merodi hook <name> [args]
merodi hook deploy me@example.com:/var/www
```

Calls the Lua function registered with `merodi.hook("<name>", ...)` and passes the extra words as strings. Needs a name.

## version

```sh
merodi version
merodi --version
```

Prints `Merodi 0.5.2`, and the git commit when built from a checkout.

## Output and exit status

Messages look like `[INFO]: text`, `[WARN]: text` and `[ERROR]: text`. After an error Merodi exits with status 1, so scripts and CI can detect a failed build.

## Help text

```
Merodi 0.5.2 - static site generator

USAGE:
  merodi <command> [args] [options]

COMMANDS:
  init, new           Create a new project
  build               Build the site
  watch               Run hooks on file changes
  clean               Remove build output
  hook <name> [args]  Run a hook
  version             Show version

OPTIONS:
  -C <dir>            Project directory (default: current)
  --release           Build in release mode (default: draft)
  -h, --help          Show this help
  -v, --version       Show version

EXAMPLES:
  merodi new -C blog
  merodi build -C blog --release
  merodi hook deploy arg1 arg2 -C blog
  merodi watch
```

{% endraw %}
{% include "foot.md" %}
