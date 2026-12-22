"""Helpers de coleção compartilhados entre módulos."""


def contains(items: list[str] | tuple[str, ...], value: str) -> bool:
    """Informa se value aparece em items."""
    return value in items
