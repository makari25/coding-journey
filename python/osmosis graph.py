import numpy as np
import matplotlib.pyplot as plt

# Your experimental data from Table 2
time_exp = [0, 5, 10, 15, 20, 25, 30, 35, 40, 45, 50, 55, 60, 65, 70, 
            75, 80, 85, 90, 95, 100, 105, 110, 115, 120]
volume_exp = [0.00, 0.15, 0.28, 0.39, 0.48, 0.56, 0.63, 0.69, 0.74, 0.78, 
              0.81, 0.84, 0.86, 0.88, 0.90, 0.91, 0.92, 0.93, 0.94, 0.95, 
              0.96, 0.97, 0.98, 0.99, 1.00]

# Parameters from your derived function
V_max = 1.00  # Maximum volume (ml)
k = 0.03277   # Rate constant (min⁻¹)

# Create theoretical curve using the exponential function
time_theory = np.linspace(0, 120, 100)  # 100 points from 0 to 120 min
volume_theory = V_max * (1 - np.exp(-k * time_theory))

# Create the graph
plt.figure(figsize=(10, 6))

# Plot experimental data points
plt.scatter(time_exp, volume_exp, color='red', s=50, label='Experimental Data', zorder=5)

# Plot theoretical curve
plt.plot(time_theory, volume_theory, 'b-', linewidth=2, label='Theoretical Curve: $V(t) = 1.00(1 - e^{-0.03277t})$')

# Add equilibrium line
plt.axhline(y=V_max, color='green', linestyle='--', alpha=0.5, label='Equilibrium (1.00 ml)')

# Customize the graph
plt.xlabel('Time (minutes)', fontsize=12, fontweight='bold')
plt.ylabel('Volume in Pipette (ml)', fontsize=12, fontweight='bold')
plt.title('Rate of Osmosis: Volume vs. Time', fontsize=14, fontweight='bold')
plt.grid(True, alpha=0.3)
plt.legend(fontsize=10)
plt.xlim(0, 125)
plt.ylim(0, 1.1)

# Add annotation for rate constant
plt.text(80, 0.4, f'Rate constant: k = {k:.4f} min⁻¹\n' +
         f'Final volume: {V_max} ml', 
         bbox=dict(boxstyle="round,pad=0.5", facecolor="yellow", alpha=0.8),
         fontsize=10)

# Show the plot
plt.tight_layout()
plt.show()

# Also print the function equation clearly
print("\n" + "="*60)
print("MATHEMATICAL MODEL FOR YOUR OSMOSIS EXPERIMENT:")
print("="*60)
print(f"Function: V(t) = {V_max:.2f} × (1 - e^(-{k:.5f}t))")
print(f"Where: V(t) = Volume in ml at time t minutes")
print(f"       e = Euler's number (~2.71828)")
print("="*60)
