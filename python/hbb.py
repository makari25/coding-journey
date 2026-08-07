import matplotlib.pyplot as plt
import numpy as np

concentration = np.array([3.7, 3.6, 3.6, 2.8, 0.9])
absorbance   = np.array([1.431, 1.448, 1.448, 1.559, 2.058])

labels = ['1. Distilled H2O', '2. Bovine', '3. CuSO4', '4. Tartrate', '5. Starch']

m, b = np.polyfit(concentration, absorbance, 1)
trendline = m * concentration + b

residuals = absorbance - trendline
ss_res = np.sum(residuals**2)
ss_tot = np.sum((absorbance - np.mean(absorbance))**2)
r2 = 1 - (ss_res / ss_tot)

plt.figure(figsize=(10, 6), facecolor='white')
plt.style.use('seaborn-v0_8-whitegrid')

plt.scatter(concentration, absorbance, color='#1f77b4', s=140,
            edgecolors='black', linewidth=1.2, zorder=5,
            label='Experimental data')

plt.plot(concentration, trendline, color='#d62728', linewidth=2.5,
         linestyle='-', zorder=4,
         label=f'Beer-Lambert fit: y = {m:.3f}x + {b:.3f}   (R² = {r2:.4f})')

offsets = [(12, -12), (12, 15), (-25, 15), (10, -15), (12, -8)]

for i, (txt, (xo, yo)) in enumerate(zip(labels, offsets)):
    plt.annotate(txt, (concentration[i], absorbance[i]),
                 xytext=(xo, yo), textcoords='offset points',
                 fontsize=9.5, fontweight='semibold',
                 bbox=dict(boxstyle='round,pad=0.2', facecolor='white', alpha=0.8))

plt.title('HBB 2202: Spectrophotometry Calibration Curve', fontsize=15, fontweight='bold', pad=15)
plt.xlabel('Concentration (arbitrary units)', fontsize=12, labelpad=8)
plt.ylabel('Absorbance (A)', fontsize=12, labelpad=8)
plt.legend(loc='upper right', frameon=True, fancybox=True, shadow=True, fontsize=10)
plt.grid(True, linestyle='--', alpha=0.5)

plt.tight_layout()
plt.show()
