# envguard

`envguard` validates environment variables against a declarative JSON schema. It can read a `.env` file, apply the process environment, report all validation errors at once, and generate a starter `.env.example` file.

## Features

- Schema-driven validation for required and optional variables
- Types: `string`, `int`, `float`, `bool`, `url`, `email`, `duration`, and `enum`
- Constraints: numeric ranges, string length, regular expressions, and allowed values
- Defaults and descriptions
- `.env` parsing with comments, quoted values (including multiline values), and `export` prefixes
- Text and JSON report output
- `.env.example` generation
- Optional strict mode for variables present in dotenv files but absent from the schema

## Build

```sh
go build ./...
go test ./...
```

## Schema example

```json
{
  "variables": [
    {
      "name": "PORT",
      "type": "int",
      "required": true,
      "default": "8080",
      "min": 1,
      "max": 65535,
      "description": "HTTP listen port"
    },
    {
      "name": "LOG_LEVEL",
      "type": "enum",
      "allowed": ["debug", "info", "warn", "error"],
      "default": "info"
    },
    {
      "name": "DATABASE_URL",
      "type": "url",
      "required": true
    },
    {
      "name": "API_KEY",
      "type": "string",
      "required": true,
      "secret": true,
      "pattern": "^[A-Za-z0-9]{32}$"
    }
  ]
}
```

## Usage

Validate the current environment and an optional `.env` file:

```sh
envguard check --schema env.schema.json --env .env
```

Multiple dotenv files can be merged in order (later files override earlier ones):

```sh
envguard check --schema env.schema.json --env .env,.env.local
```

JSON output:

```sh
envguard check --schema env.schema.json --format json
```

Reject variables that appear in dotenv files but are not declared by the schema:

```sh
envguard check --schema env.schema.json --env .env --strict
```

Generate `.env.example`:

```sh
envguard example --schema env.schema.json --output .env.example
```

Exit status is `0` when validation succeeds, `1` when validation fails, and `2` for usage or runtime errors.
