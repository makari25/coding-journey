"""
SZL 2210 Practical 3: Biuret Assay - Experimental vs Theoretical Standard Curves
Single graph with two lines. Legend positioned at lower right corner.
Run from command line: python biuret_comparison.py
"""

import matplotlib.pyplot as plt
import numpy as np
from scipy import stats

# ============================================================
# EXPERIMENTAL DATA (YOUR INVALID RESULTS)
# ============================================================
# BSA stock = 10 mg/mL. Final reaction volume = 5 mL (1 mL sample + 4 mL Biuret)
# Concentration (mg/mL) in cuvette = (BSA mL * 10) / 5 = 2 * BSA mL
exp_conc = np.array([0.0, 0.4, 0.8, 1.2, 1.6, 2.0])  # mg/mL
exp_absorbance = np.array([1.654, 1.731, 1.667, 1.665, 1.646, 1.649])  # OD at 540 nm

# Experimental linear regression
slope_exp, intercept_exp, r_value_exp, _, _ = stats.linregress(exp_conc, exp_absorbance)
r2_exp = r_value_exp ** 2

# ============================================================
# THEORETICAL (IDEAL) DATA
# ============================================================
ideal_absorbance = np.array([0.000, 0.120, 0.240, 0.360, 0.480, 0.600])
slope_ideal, intercept_ideal, r_value_ideal, _, _ = stats.linregress(exp_conc, ideal_absorbance)
r2_ideal = r_value_ideal ** 2

# ============================================================
# CREATE SINGLE GRAPH WITH TWO LINES
# ============================================================
plt.figure(figsize=(10, 7))

# Plot experimental data (red, dashed line)
plt.scatter(exp_conc, exp_absorbance, color='red', s=80, label='Experimental (your data)', zorder=5)
x_line = np.linspace(0, 2.2, 100)
y_line_exp = slope_exp * x_line + intercept_exp
plt.plot(x_line, y_line_exp, color='red', linestyle='--', linewidth=2,
         label=f'Experimental fit: y = {slope_exp:.3f}x + {intercept_exp:.3f} (R² = {r2_exp:.3f})')

# Plot theoretical data (blue, solid line)
plt.scatter(exp_conc, ideal_absorbance, color='blue', s=80, marker='s', label='Theoretical (ideal Biuret)', zorder=5)
y_line_ideal = slope_ideal * x_line + intercept_ideal
plt.plot(x_line, y_line_ideal, color='blue', linestyle='-', linewidth=2,
         label=f'Theoretical fit: y = {slope_ideal:.3f}x + {intercept_ideal:.3f} (R² = {r2_ideal:.3f})')

# Labels, title, legend (positioned at lower right), and grid
plt.xlabel('BSA Concentration (mg/mL in final reaction volume)', fontsize=12, fontweight='bold')
plt.ylabel('Absorbance at 540 nm (OD₅₄₀)', fontsize=12, fontweight='bold')
plt.title('Biuret Assay Standard Curve: Experimental ( vs Theoretical\nSZL 2210 Practical 3', fontsize=14, fontweight='bold')
plt.grid(True, linestyle=':', alpha=0.7)
plt.xlim(0, 2.2)
plt.ylim(0, 2.0)

# Legend moved to lower right corner
plt.legend(loc='lower right', fontsize=10)

# Annotation explaining the experimental failure (placed at upper left to avoid legend)
plt.annotate('Experimental data shows NO correlation\nwith protein concentration (R² ≈ 0)',
             xy=(1.0, 1.5), xytext=(0.2, 1.75),
             arrowprops=dict(arrowstyle='->', color='red'),
             fontsize=10, color='red', ha='left')

plt.tight_layout()
plt.savefig('biuret_comparison_curve.png', dpi=300, bbox_inches='tight')
print("\nGraph saved as 'biuret_comparison_curve.png' (300 DPI)")
plt.show()

# Print regression results to console
print(f"\nExperimental: y = {slope_exp:.4f}x + {intercept_exp:.4f}, R² = {r2_exp:.4f}")
print(f"Theoretical: y = {slope_ideal:.4f}x + {intercept_ideal:.4f}, R² = {r2_ideal:.4f}")
