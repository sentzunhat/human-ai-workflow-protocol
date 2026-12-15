# HAWP social-card handoff

The owner selected `website/static/social-card.png` (1200 × 630) as the HAWP
social card. Its vector source is `website/static/social-card.svg`.

For the default card, use this text for both `og:image:alt` and
`twitter:image:alt` once the site's public HTTPS host and image URL are
verified:

> HAWP: Shape the work before execution begins. A five-node diagram sits
> beside the Human-AI Workflow Protocol title.

Pair each alt tag with its image tag and keep the dimensions at 1200 × 630.
Check that the absolute card URL returns the approved PNG over HTTPS before
adding it to the production page. Do not add unverified canonical or social
URLs to local or development builds. The alternate light and dark card
variants were removed from this branch at the owner's request.
