# Decred Mapper

<p align="center">
  <a href="https://decredmap.tech/">
    <img src="docs/decredmap-live.jpg" alt="Capture du site Decred Mapper montrant le globe terrestre 3D, les nœuds et les panneaux de données" width="100%">
  </a>
</p>

<p align="center"><a href="https://decredmap.tech/"><strong>Open the live Decred Mapper →</strong></a></p>

An independent, community-built view of Decred’s public peer network. The live site combines an interactive 3D globe, node and network details, mining indicators, and daily reachable-node history. Locations are approximate and based on IP geolocation.

> Screenshot of the live site, captured on 15 December 2026. Node counts and indicators change as the live data refreshes.

## Features

- Interactive 3D Earth with daytime imagery and grouped node markers.
- Public-node details and IP search on the live site.
- Country, hosting-network, and user-agent summaries.
- Network indicators and a daily history of reachable-node counts.
- English and French interface.

The crawler discovers and checks public Decred peers. Counts describe reachability at the time of the crawl; they do not prove that a node is synchronized. Historical observations start when history collection is enabled, and missing days are not interpolated.

## Node count history

After the 08:00 Europe/Paris daily crawl completes, Mapper stores the first
positive reachable-node count for that local day in `history.json` beside
`nodes.json`. The history starts when this version first runs; old daily counts
cannot be reconstructed from the node cache. `/api/history` returns up to 400
daily observations, and the **History** tab in the Data window shows the latest
30. A trend is displayed only after observations from at least two days exist.
Missing days are not interpolated. Back up `history.json` when moving the
service to another host. This file may contain node IPs and should not be
committed to the repository.

## Public web mode

Run with `-public` when serving the site through a public hostname. This removes
the IP search and individual node address endpoints and hides the related
controls in the interface. Keep the Go server bound to `127.0.0.1` behind an
HTTPS reverse proxy; do not expose its port directly to the Internet.

Example: `go run . -listen 127.0.0.1:8112 -public`

To keep the IP search and node address details available only on the same
computer, add a separate private listener:

`go run . -listen 127.0.0.1:8112 -private-listen 127.0.0.1:8113 -public`

Point the public proxy only at port 8112. Open `http://127.0.0.1:8113/` on the
computer for the private view. Both listeners share one crawler.

The crawler needs outbound access to the Decred network and the data providers
used by the site. Configure the HTTPS proxy, domain, and system service for the
host before publishing.

## Attribution

This project is a modified version of [Jamie Holdstock’s dcrmapper](https://github.com/jholdstock/dcrmapper). The crawler and existing Decred Mapper functionality have been retained and extended with a redesigned interface, a 3D globe, network indicators, IP search, and daily node-count history.

## Geolocation

Mapper uses [ip-api.com](https://ip-api.com/) for IP geolocation. Geolocations are estimates and may identify a nearby city or region rather than a node’s physical location.
