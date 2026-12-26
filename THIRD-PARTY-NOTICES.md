# Third-party notices

TNYlab includes code from [Beszel](https://github.com/henrygd/beszel),
Copyright (c) 2024 henrygd. Keep the [MIT license](LICENSE) with copies.
The separately licensed material below retains its own terms. Distribute this
notice and the accompanying [license texts](licenses/assets/) with the
relevant files, including when embedded in an executable.

## Bundled web fonts

**Inter Variable** by Rasmus Andersson. Copyright (c) 2016 The Inter Project Authors.
The file `internal/site/public/static/InterVariable.woff2` matches the
[Inter v4.0 web font](https://github.com/rsms/inter/blob/v4.0/docs/font-files/InterVariable.woff2)
byte for byte. The font reports version 4.000 (git-a52131595).
The [upstream license](https://github.com/rsms/inter/blob/v4.0/LICENSE.txt)
is included as [SIL Open Font License 1.1](licenses/assets/Inter-OFL-1.1.txt).

**Twemoji Country Flags** uses [Twemoji artwork](https://github.com/twitter/twemoji#license),
Copyright 2019 Twitter, Inc and other contributors, under
[Creative Commons Attribution 4.0 International](https://creativecommons.org/licenses/by/4.0/)
([full terms](licenses/assets/Twemoji-CC-BY-4.0.txt)).
Mozilla converted the artwork into the [Twemoji Mozilla](https://github.com/mozilla/twemoji-colr)
color font. [TalkJS](https://github.com/talkjs/country-flag-emoji-polyfill#how-it-works)
created a country flag subset in WOFF2 format. The bundled
`internal/site/src/assets/TwemojiCountryFlags.woff2` matches
`dist/TwemojiCountryFlags.woff2` from
[country-flag-emoji-polyfill 0.1.10](https://www.npmjs.com/package/country-flag-emoji-polyfill/v/0.1.10)
byte for byte. Its internal name and version are Twemoji Mozilla 0.6.0.
The site serves the subset locally for regional indicators U+1F1E6–U+1F1FF.
The [Mozilla notice](licenses/assets/Twemoji-Mozilla.txt) and
[TalkJS notice](licenses/assets/TalkJS-Country-Flag-Emoji-Polyfill.txt)
distinguish the Apache 2.0 font tooling and MIT polyfill code from the CC BY
artwork. The notices include the applicable warranty disclaimers.

| File | SHA-256 |
| --- | --- |
| InterVariable.woff2 | `8af7bd5b545567adffb3dfceb5bedb353a522d7bf1b3a2b8af7b6064156babc0` |
| TwemojiCountryFlags.woff2 | `9f04f14429bb6a9f415c7a4dd902a918d7e81a4f7526c415496fdb063954e3b8` |

## SVGs adapted for React

The components in `internal/site/src/components/ui/icons.tsx` adapt the
following designs. Changes include simplified path coordinates, stroke and
fill changes, and accessibility attributes. Versions identify published
reference copies used to check the artwork and license. The original import
versions are not recorded for every component.

| Components | Artwork and reference source | Terms and credits |
| --- | --- | --- |
| TuxIcon, ThermometerIcon, PlugChargingIcon | [Phosphor Icons](https://github.com/phosphor-icons/core), `@phosphor-icons/core` 2.1.1, linux-logo-bold, thermometer-fill, plug-charging-bold | [MIT](licenses/assets/Phosphor-MIT.txt) |
| WindowsIcon, ChartAverage, ChartMax | [IconPark](https://github.com/bytedance/IconPark), `@icon-park/svg` 1.4.2, windows (常留留), average and maximum (金磊). The charts use solid reference lines. | Copyright 2019-present Bytedance Inc. [Apache 2.0](licenses/assets/Apache-2.0.txt) |
| AppleIcon | [UIW](https://github.com/uiwjs/icons), `@uiw/icons` 2.6.10, icon/apple.svg | [MIT](licenses/assets/UIW-MIT.txt) |
| BatteryLowIcon, BatteryMediumIcon, BatteryHighIcon, BatteryFullIcon | [Material Design Icons](https://github.com/Templarian/MaterialDesign), `@mdi/svg` 7.4.47, battery-20, battery-50, battery-80, battery, credited to Google | [Pictogrammers terms](licenses/assets/Pictogrammers.txt), [Apache 2.0](licenses/assets/Apache-2.0.txt) |
| DockerIcon | [Ionicons](https://github.com/ionic-team/ionicons), `ionicons` 7.4.0, logo-docker | [MIT](licenses/assets/Ionicons-MIT.txt) |
| Rows | [MingCute Design](https://github.com/Richard9394/MingCute), `mingcute_icon` 2.9.5, rows_3_line | [Apache 2.0](licenses/assets/Apache-2.0.txt) |
| EthernetIcon, SquareArrowRightEnterIcon | [Lucide](https://github.com/lucide-icons/lucide), `lucide-static` 0.456.0 ethernet-port and 0.577.0 square-arrow-right-enter | [ISC 0.456.0](licenses/assets/Lucide-0.456.0-ISC.txt), [ISC and Feather notices 0.577.0](licenses/assets/Lucide-0.577.0-ISC.txt) |
| GpuIcon | [Hugeicons](https://github.com/hugeicons/hugeicons-react), GpuIcon, also in `@hugeicons/core-free-icons` 4.5.1 | [Halal Labs MIT](licenses/assets/Hugeicons-React-MIT.txt), [Hugeicons MIT](licenses/assets/Hugeicons-MIT.txt) |
| HourglassIcon | [Remix Icon v4.6.0](https://github.com/Remix-Design/RemixIcon/blob/v4.6.0/icons/System/hourglass-2-fill.svg), hourglass-2-fill, Remix Design | [Apache 2.0](licenses/assets/Apache-2.0.txt) under the [v4.6.0 license](https://github.com/Remix-Design/RemixIcon/blob/v4.6.0/License) |
| WebSocketIcon | [SVG Logos](https://github.com/gilbarbara/logos/blob/2a2939b29ae8272d0157ce998a4d80ef7ddaab66/logos/websocket.svg), websocket, collected by Gil Barbara | [CC0 1.0](licenses/assets/CC0-1.0.txt) for the collection |

FreeBsdIcon and ProxmoxIcon are original BSD lettering and stacked display
symbols drawn for this interface.

**Brand review before distribution.** The remaining product marks identify
compatible systems and services. No endorsement is implied. Icon collection
licenses cover only the rights their authors hold.
[SVG Logos](https://github.com/gilbarbara/logos) explicitly identifies the logos
as the property of their respective owners. Check use of modified marks against
the applicable brand terms and resolve any missing permissions before release.

## Adapted source code

The self-updater in `internal/ghupdate/ghupdate.go` modifies PocketBase’s
[ghupdate package](https://github.com/pocketbase/pocketbase/tree/v0.29.3/plugins/ghupdate).
Copyright (c) 2022 - present, Gani Georgiev.
The [MIT notice](licenses/assets/PocketBase-MIT.txt) accompanies this code
even when PocketBase is absent from a particular binary’s module list.

## Build-specific dependencies and packaging

The inventory above covers files checked into the source tree. Generate and
retain separate notices for each release build. The frontend build writes
`static/notices.txt` with bundled package notices and these source notices.
The preview package uses `notices/frontend.txt` and per-target Go notices
such as `notices/go-linux-amd64.txt` and `notices/go-windows-amd64.txt`.
Check the actual binaries and installer contents again when targets, build
flags, dependencies or packaged files change.

A hub-only package excludes the separate Windows agent tools. Before shipping
any Windows agent bundle containing smartctl (GPL), LibreHardwareMonitor
(MPL) or PawnIO (LGPL), verify the exact files, versions and license terms.
Include all required notices and satisfy the applicable source, modification
and relinking obligations. The hub notices do not cover those additional files.
