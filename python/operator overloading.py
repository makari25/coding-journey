class Length:
    def __init__(self, cm, mm):
        self.cm = cm
        self.mm = mm

    def __str__(self):
        return 'Length (%d cm, %d mm)' % (self.cm, self.mm)

    def __add__(self, other):
        total_cm = self.cm + other.cm
        total_mm = self.mm + other.mm

        # Convert mm to cm if mm >= 10
        if total_mm >= 10:
            extra_cm = total_mm // 10
            total_cm += extra_cm
            total_mm = total_mm % 10

        return Length(total_cm, total_mm)

# Create two Length objects
l1 = Length(2, 6)
l2 = Length(5, 3)

# Add and print the result
print(l1 + l2)  # Should print: Length (7 cm, 9 mm)
