"""Warehouse helpers.

The module docstring is not bound to any symbol.
"""

# Module-level constants are symbols.
MAX_PALLETS = 32


def fetch(order_id):
    """Fetch one order; locals are not constants."""
    pending = 0
    return pending


async def ship(order_id):
    return order_id


# Decorators are defined in-file so the fixture is valid Python; each one
# returns its argument, so decoration changes nothing observable.
def cache(fn):
    return fn


def register(cls):
    return cls


# A decorated function binds its doc above the decorator.
@cache
def cached_fetch(order_id):
    return order_id


# A decorated class is a single type symbol, not two.
@register
class Warehouse:
    """A storage location."""

    CAPACITY = 64

    def store(self, pallet):
        def audit(pallet):
            return pallet

        return audit(pallet)

    @staticmethod
    def label(pallet):
        return str(pallet)

    async def flush(self):
        return None
