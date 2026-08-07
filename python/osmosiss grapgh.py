import matplotlib.pyplot as plt
import numpy as np

data = [
    (0, 0),
    (5, 0.30),
    (10, 0.40),
    (15, 0.50),
    (20, 0.60),
    (25, 0.70),
    (30, 0.80),
    (35, 0.85),
    (40, 0.95),
    (45, 1.00),
    (50, 1.05),
    (55, 1.10),
    (60, 1.15),
    ]
data.sort(key=lambda x: x[0])
times = [point[0] for point in data]
pressures = [point[1] for point in data]

plt.figure(figsize=(10, 6))
plt.plot(times, pressures, 'bo-', linewidth=2, markersize=8, label = 'osmotic pressure')

plt.xlabel('Time (minutes)', fontsize=12, fontweight='bold')
plt.ylabel('Volume in Pipette (ml)', fontsize=12, fontweight='bold')
plt.title('Rate of Osmosis: Volume vs. Time', fontsize=14, fontweight='bold')
plt.grid(True, alpha=0.3)

for i , (t, p) in enumerate(data):
    plt.annotate(f'({t}, {p})',
                 (t, p),
                 textcoords="offset points",
                 xytext=(0,10),
                 ha='center',
                 fontsize=10)
plt.tight_layout()
plt.legend()
plt.show()

print("Time (min) | Osmotic pressure")
print("_" * 30)
for t, p in data:
    print(f"{t:^10} | {p:^16}")
