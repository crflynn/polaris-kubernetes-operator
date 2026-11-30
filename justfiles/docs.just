# Keep commands alphabetized.

# Build the user documentation site.
docs:
    @zensical build --strict

# Serve the user documentation site with live reload.
docs-serve:
    @zensical serve

# Serve Go package documentation.
docs-pkgsite:
    @{{go-tool}} pkgsite -http=localhost:8080 .
