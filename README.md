# Flicker for Kite

[简体中文](README.zh-CN.md)

Run acceptance for a version: your agent drafts the plan and submits screenshots and logs; you confirm the plan, review each item and decide.

## Connect your account

Install the Flicker plugin in Kite 0.53.0 or newer and sign in with your Lumenlan account once. Kite asks only for the `flicker:mcp` permission. Reading runs directly; some actions ask you first every time.

## Develop

The plugin is remote only: there is no local program and no interface to build. Packaging uses Make, jq and zip.

- `make check` builds `dist/flicker-<version>-any.zip`, runs the tests and checks the icon.
- To update the tool definitions, replace the entries in `testdata/tools.json` with what the service currently publishes, then run `make schemas`. Adding or removing a tool also means editing `plugin.json` and the table in `manifest_test.go`.

The release workflow can be run by hand as a rehearsal; it lists the files and their SHA-256 digests without publishing.

## License

[Apache-2.0](LICENSE)
