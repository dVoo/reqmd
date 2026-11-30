//! Inventory domain types.
//!
//! Crate-level docs end the doc walk of the first item below.

/// Inventory holds stock of items of type T.
#[derive(Debug, Clone)]
/// The generic parameter is the item type.
pub struct Inventory<T> {
    items: Vec<T>,
}

/// Countable items expose their size.
pub trait Countable {
    /// Signature only: no body, so this is a declaration.
    fn count(&self) -> usize;

    /// Default method: has a body, but is still a trait method.
    fn is_empty(&self) -> bool {
        self.count() == 0
    }
}

impl<T> Countable for Inventory<T> {
    fn count(&self) -> usize {
        self.items.len()
    }
}

/// The receiver of a generic impl is the base type, not the path.
impl crate::Inventory<String> {
    /// Peek returns the first item without consuming it.
    pub fn peek(&self) -> Option<&String> {
        self.items.first()
    }
}

/// A free function, not a method.
pub fn sum(a: u32, b: u32) -> u32 {
    /// Function-local items are not symbols.
    type Pair = (u32, u32);
    const OFFSET: u32 = 1;
    static CACHE: u32 = 0;
    let _pair = Pair(a, b);
    a + b + OFFSET + CACHE
}

/// `#[cfg(test)]` alone does not mark a symbol as a test.
#[cfg(test)]
fn test_only_limit() -> usize {
    1
}

/// A test attribute marks a symbol as a test.
#[test]
fn empty_inventory_counts_nothing() {
    let inventory: Inventory<u8> = Inventory { items: Vec::new() };
    assert_eq!(inventory.count(), 0);
}

/// A `#[cfg(test)]` module yields no symbol of its own.
#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn async_round_trip() {
        assert_eq!(sum(1, 2), 3);
    }

    #[test]
    fn counts_items() {
        let inventory = Inventory { items: vec![1u8] };
        assert_eq!(inventory.count(), 1);
    }
}
