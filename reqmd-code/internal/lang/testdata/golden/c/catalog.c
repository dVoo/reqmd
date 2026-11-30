/* Catalog storage.
 * One entry per part, sized ahead of time.
 */
#define CATALOG_MAX 128

// CatalogEntry keeps one part.
typedef struct CatalogEntry {
    int id;
} CatalogEntry;

// Forward declaration only: no body, so no type symbol.
struct CatalogBackend;

// Prototype only: a declaration, not a definition, so no function symbol.
int catalog_init(int capacity);

// CatalogCount returns the number of live entries.
// Two `//` lines bind as one doc comment.
int catalog_count(const struct CatalogEntry *entries) {
    // Function-local type: not a top-level symbol.
    struct LocalEntry {
        int id;
    };
    // Function-local variable: not a top-level symbol either.
    struct LocalEntry local = {0};
    return local.id;
}

#define CATALOG_NAME "catalog"
int catalog_capacity = CATALOG_MAX;
