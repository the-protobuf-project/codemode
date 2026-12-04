# Configuration

## Plugin parameters

```yaml
# buf.gen.yaml
version: v2
plugins:
  - local: protoc-gen-codemode
    out: gen
    strategy: all                       # one catalog across every service
    opt:
      - lang=typescript                 # or a comma-separated list, or all; typescript is the only one today
      - config=codemode.yaml            # relative to where buf runs
      - import_extension=.ts            # .ts (Node, Bun, Deno), .js (compiled), none (bundlers)
      - runtime_prefix=@the-protobuf-project/   # code imports <prefix>protobuf, network, codemode
```

## codemode.yaml

Every key is optional. Generation settings shape the output; runtime settings
are written to `codemode/config.ts`, which you pass to `createCodemode`.
[`schema/codemode.schema.json`](../schema/codemode.schema.json) validates it in
editors: add `# yaml-language-server: $schema=<path>` at the top.

```yaml
version: v1
include: ["library.v1.*"]   # service full-name globs; default: all
exclude: ["*.Internal*"]
methods_default: include    # include: every method | exclude: only marked methods
naming: lowerCamel          # lowerCamel: library.createBook | snake: library.create_book
approval:
  destructive: require      # require | allow
  elicitation: require      # require | allow
  infer_from_aip: true      # unannotated Delete*, Purge*, Remove* count as destructive
discovery: progressive      # progressive: namespaces in the description | inline: every type
executor:
  timeout: 30s              # per sandbox pass
  memory_mb: 64
  outbound: none            # none | allowlist
  allow: []                 # with allowlist: "api.example.com", "*.example.com" (HTTPS only)
runtime:
  max_executions: 50        # finished executions kept
  paused_ttl: 24h           # expirePaused() default
  max_value_bytes: 1000000  # largest argument, result or step value recorded
  result_budget_tokens: 6000
mcp:
  expose: code              # code | search_execute
typescript:                 # options of lang=typescript; other languages get their own section
  import_extension: .ts     # .ts (Node, Bun, Deno), .js (compiled), "" (bundlers)
  runtime_prefix: "@the-protobuf-project/"   # code imports <prefix>protobuf, network, codemode
```

## Choosing discovery

`progressive` keeps the tool description short: the namespaces, their
instructions, and the `codemode` API. The model calls
`codemode.describe("library.createBook")` for a method's types. Use it for large
APIs.

`inline` puts every type and method in the description, so the model needs no
lookups. It suits APIs of up to about 30 methods.

## Exposing only some methods

By default every method of a selected service is in the sandbox, and
`exclude: true` hides one. To expose only the methods you pick, set
`methods_default: exclude`. A method is then in the sandbox when it carries
`(mcp.v1.tool)`, the marker `protoc-gen-mcp` reads with `tools=annotated` too,
or is listed under `methods` with `include: true`:

```yaml
methods_default: exclude
methods:
  library.v1.LibraryService.ListBooks:
    include: true            # for a proto you cannot annotate
```

A `codemode.v1.method` option does not mark a method by itself, and `exclude`
still wins over a mark. A service left with no method is not in the sandbox. A
revert must target a method in the sandbox; generation fails and names it
otherwise.

## Overriding annotations

`services` and `methods` set `codemode.v1` options by full name. Use them for
protos you can't annotate, such as a dependency or another team's published
module. Fields you set win over the annotation, and anything you leave out
keeps it.

```yaml
services:
  freebusy.allocation.v1.HoldService:
    namespace: holds
    instructions: Hold first, then confirm with reservations.createReservation.
methods:
  freebusy.allocation.v1.HoldService.CreateHold:
    revert:                 # rollback releases the hold
      method: ReleaseHold
      fields: { name: result.name }
  freebusy.reservation.v1.ReservationService.CreateReservation:
    approval: required      # required | none
  freebusy.webhook.v1.WebhookService.GetDelivery:
    exclude: true
```

A name that matches no service or method in the request fails generation, so a
typo can't silently drop an approval.
