# dcrmapper

Crawls the Decred network to build a world map displaying every publicly
accessible full node.

Uses <https://ip-api.com/> for IP geolocation.

## Node count history

After the 08:00 Europe/Paris daily crawl completes, Mapper stores the first
positive reachable-node count for that local day in `history.json` beside
`nodes.json`. The history starts
when this version first runs; old daily counts cannot be reconstructed from the
node cache. `/api/history` returns up to 400 daily observations, and the
**History** tab in the Data window shows the latest 30. A trend is displayed
only after observations from at least two days exist. Missing days are not
interpolated. Back up `history.json` when moving the service to another host.

## Public web mode

Run with `-public` when serving the site through a public hostname. This removes
the IP search and individual node address endpoints and hides the related
controls in the interface. Keep the Go server bound to `127.0.0.1` behind an
HTTPS reverse proxy; do not expose its port directly to the Internet.

Example: `go run . -listen 127.0.0.1:8112 -public`

To keep the IP search and node address details available only on the same
computer, add a separate private listener:

`go run . -listen 127.0.0.1:8112 -private-listen 127.0.0.1:8113 -public`

Point the public tunnel only at port 8112. Open `http://127.0.0.1:8113/` on
the computer for the private view. Both listeners share one crawler.

The crawler runs in this mode, so allow it outbound access to the Decred
network and the data providers used by the site. Configure the HTTPS proxy,
domain and system service for the actual host before publishing.

## Attribution

This project is a modified version of [Jamie Holdstock's dcrmapper](https://github.com/jholdstock/dcrmapper), reproduced and modified with the original author's permission. The crawler and existing Decred Mapper functionality have been retained and extended with a redesigned interface, a 3D globe, network indicators, IP search, and daily node-count history.

No separate open-source license has been added to this repository. Public visibility alone does not grant permission to reuse or redistribute this modified code; contact the maintainers for licensing terms.
