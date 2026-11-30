// Inventory tracks stock levels.

// StockItem is a plain record.
struct StockItem {
    long name;
    int count;
};

#define MAX_ITEMS 128

using ItemAlias = StockItem;

class Inventory {
public:
    // In-class member declaration.
    int add(int amount);

    // Inline member definition.
    int total() const { return total_; }

private:
    int total_ = 0;
};

// Out-of-line member definition of the declaration in the class above.
int Inventory::add(int amount) {
    total_ += amount;
    return total_;
}

// A free function, not a method.
int clamp(int value) {
    int local = value > MAX_ITEMS ? MAX_ITEMS : value;
    return local;
}
