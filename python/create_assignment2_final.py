from docx import Document
from docx.shared import Pt, Inches, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH, WD_LINE_SPACING
from docx.enum.style import WD_STYLE_TYPE

# ----------------------------- Helper Functions -----------------------------
def set_normal_style(doc):
    style = doc.styles['Normal']
    style.font.name = 'Times New Roman'
    style.font.size = Pt(12)
    style.paragraph_format.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    style.paragraph_format.line_spacing = 1.5
    style.paragraph_format.space_after = Pt(0)
    style.paragraph_format.space_before = Pt(0)

def add_heading(doc, text, level=1):
    heading = doc.add_heading(text, level=level)
    for run in heading.runs:
        run.font.name = 'Times New Roman'
        run.font.size = Pt(14 if level == 1 else 12)
        run.font.color.rgb = RGBColor(0, 0, 0)
    heading.paragraph_format.line_spacing = 1.5
    return heading

def add_blue_paragraph(doc, text, font_size=12, bold=False):
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = p.add_run(text)
    run.font.name = 'Times New Roman'
    run.font.size = Pt(font_size)
    run.font.color.rgb = RGBColor(0, 0, 255)  # blue
    run.bold = bold
    p.paragraph_format.line_spacing = 1.5
    return p

def add_body_paragraph(doc, text, indent=False):
    p = doc.add_paragraph(text)
    p.paragraph_format.line_spacing = 1.5
    p.paragraph_format.alignment = WD_ALIGN_PARAGRAPH.JUSTIFY
    if indent:
        p.paragraph_format.first_line_indent = Inches(0.5)
    for run in p.runs:
        run.font.name = 'Times New Roman'
        run.font.size = Pt(12)
        run.font.color.rgb = RGBColor(0, 0, 0)
    return p

# ----------------------------- Create Document -----------------------------
doc = Document()
set_normal_style(doc)

# ===================== COVER PAGE (ALL BLUE, ALL CAPS) =====================
add_blue_paragraph(doc, "JOMO KENYATTA UNIVERSITY OF AGRICULTURE AND TECHNOLOGY", font_size=14, bold=True)
add_blue_paragraph(doc, "")
add_blue_paragraph(doc, "HBB2202: BIOCHEMICAL TECHNIQUES AND INSTRUMENTATION", font_size=13, bold=True)
add_blue_paragraph(doc, "ASSIGNMENT 2", font_size=13, bold=True)
add_blue_paragraph(doc, "")
add_blue_paragraph(doc, "SUBMITTED BY:", font_size=12, bold=True)
add_blue_paragraph(doc, "RAMSEY MAKARI WANYONYI", font_size=12, bold=True)
add_blue_paragraph(doc, "REGISTRATION NO: SCB222-0187/2024", font_size=12, bold=True)
add_blue_paragraph(doc, "DEPARTMENT: ZOOLOGY", font_size=12, bold=True)
add_blue_paragraph(doc, "COURSE: BSC GENOMIC SCIENCE", font_size=12, bold=True)
add_blue_paragraph(doc, "")
add_blue_paragraph(doc, "DATE: MAY 2026", font_size=12, bold=True)

# Page break after cover
doc.add_page_break()

# ===================== QUESTION 1 =====================
add_heading(doc, "1. Principle and Major Components of a Spectrophotometer Used in Biochemical Analysis", level=1)
add_body_paragraph(doc, "Principle of Operation")
add_body_paragraph(doc, "Spectrophotometry is a cornerstone of biochemical analysis, relying on the fundamental interaction between light and matter. The core principle is that molecules and atoms selectively absorb specific wavelengths of electromagnetic radiation based on their unique electronic structure. When a beam of polychromatic light passes through a solution, certain wavelengths are absorbed by the solute molecules, exciting their electrons from a ground state to a higher energy state. The light that is transmitted is therefore missing those specific wavelengths. A spectrophotometer is the instrument designed to quantify this phenomenon by generating light, isolating specific wavelengths, passing it through a sample, and measuring the amount of light that emerges. This measurement, known as absorbance (A), is the logarithm of the ratio of incident light intensity (I₀) to transmitted light intensity (I_t), given by A = log(I₀/I_t). By measuring absorbance at the optimal wavelength for a compound, scientists can perform both qualitative (identifying a substance by its unique absorption pattern or spectrum) and quantitative (determining the exact concentration) analysis.")
add_body_paragraph(doc, "Major Components of a Spectrophotometer")
add_body_paragraph(doc, "A modern UV-Visible spectrophotometer is a precisely engineered instrument composed of five essential functional units.")
add_body_paragraph(doc, "[Diagram 1.1: Schematic of a Single-Beam Spectrophotometer (Light Source → Monochromator → Sample Cuvette → Detector → Display)]")
add_body_paragraph(doc, "1. Light Source: The instrument requires a stable source of radiant energy across a broad spectrum. For measurements in the visible (VIS) range, a tungsten-halogen lamp is commonly used. For the ultraviolet (UV) range (below ~350 nm), a deuterium arc lamp is required. Many UV-Vis instruments house both and automatically switch between them.")
add_body_paragraph(doc, "2. Monochromator: This is the wavelength-selection device. Its function is to isolate a narrow, single band of wavelengths from the broad output of the light source. It typically consists of an entrance slit to narrow the incoming light, a dispersive element (either a prism or, more commonly, a diffraction grating) that separates the light into its component wavelengths, and an exit slit to select the desired monochromatic light beam.")
add_body_paragraph(doc, "3. Sample Container (Cuvette): The sample is held in a transparent cell called a cuvette. The material of the cuvette is critical and must be transparent at the measurement wavelength. Standard glass or plastic cuvettes absorb UV light and are only suitable for the visible range. For UV measurements (below ~300 nm), specialized and more expensive quartz cuvettes are mandatory as they are transparent to UV radiation.")
add_body_paragraph(doc, "4. Detector: After the light has passed through the sample, its intensity is measured by a photodetector. This component converts the photon energy into an electrical signal. Common types include photodiodes and highly sensitive photomultiplier tubes (PMTs), with PMTs often used for detecting low light levels.")
add_body_paragraph(doc, "5. Signal Processor and Readout: The electrical signal from the detector is processed, mathematically converted into transmittance or absorbance, and displayed on a digital meter or computer interface.")
add_body_paragraph(doc, "Instruments are broadly classified into single-beam and double-beam designs. Single-beam instruments measure the sample and a reference blank sequentially. Double-beam instruments, which are more common in modern biochemistry, split the light into two paths to simultaneously measure the sample and a reference. This design automatically corrects for fluctuations in the light source and detector drift, offering superior stability and reproducibility.")

# ===================== QUESTION 2 =====================
add_heading(doc, "2. Explain the Beer-Lambert Law and Its Relationship to Absorbance and Concentration Measurements", level=1)
add_body_paragraph(doc, "Explanation of the Beer-Lambert Law")
add_body_paragraph(doc, "The Beer-Lambert Law, often referred to simply as Beer's Law, is the fundamental quantitative relationship that connects the absorbance of light to the concentration of the absorbing species and the distance the light travels through the sample. It states that the absorbance of a solution is directly proportional to the concentration of the solute and the path length of the light. The law is expressed mathematically as:")
add_body_paragraph(doc, "A = ε c l", indent=True)
add_body_paragraph(doc, "Where: - A is the Absorbance (unitless). - c is the concentration of the absorbing species (typically in mol/L or M). - l is the path length of the light through the sample (typically 1 cm in a standard cuvette). - ε (epsilon) is the Molar Extinction Coefficient (or Molar Absorptivity). It is a constant specific to a given molecule at a specific wavelength, and it represents how strongly that molecule absorbs light. For instance, the extinction coefficient for NADH at 340 nm is 6220 M⁻¹cm⁻¹.")
add_body_paragraph(doc, "The historical development of the law is credited to multiple scientists. In 1729, Pierre Bouguer noted the exponential relationship with thickness, followed by Johann Lambert in 1760. Later, in 1852, August Beer established the linear relationship with concentration, which together form what we know today.")
add_body_paragraph(doc, "Relationship to Absorbance and Concentration")
add_body_paragraph(doc, "The power of Beer's Law lies in its simple linear relationship, which is the basis for virtually all quantitative spectrophotometric assays. The equation A = ε c l can be rearranged to solve for the unknown concentration of an analyte, c = A / (ε l). In practice, a standard calibration curve is constructed by measuring the absorbance of several solutions with known concentrations. A plot of A versus c yields a straight line with a slope of ε l and a y-intercept of zero (A=0 when c=0). The absorbance of an unknown sample can then be interpolated on this line to determine its concentration accurately.")
add_body_paragraph(doc, "Despite its utility, the Beer-Lambert Law is not without limitations. The most significant is that it is a limiting law, meaning it is strictly valid only for dilute solutions (<0.01 M). At high concentrations, the absorbing molecules interact with each other, altering their absorptivity and causing a nonlinear deviation, or a loss of linearity in the calibration curve. Additional fundamental deviations can arise from the use of polychromatic (not perfectly pure single-wavelength) light. Chemical deviations can also occur if the analyte participates in a concentration-dependent equilibrium, such as the dissociation or aggregation of molecules. Understanding these limitations is crucial for any researcher to ensure the accuracy and reliability of their quantitative data.")

# ===================== QUESTION 3 =====================
add_heading(doc, "3. Describe the Application of Spectrophotometry in Enzyme Assays, Giving Suitable Examples and Explaining the Importance of Wavelength Selection and Spectrum Analysis in Biochemical Experiments", level=1)
add_body_paragraph(doc, "Application in Enzyme Assays")
add_body_paragraph(doc, "Spectrophotometry is arguably the most powerful and widely used technique for studying enzyme kinetics. Since most enzyme reactions involve the conversion of a substrate to a product, and one of these species may absorb light differently, the reaction can be monitored in real-time by simply measuring the change in absorbance at a specific wavelength. This allows for the continuous, non-destructive determination of reaction rates, which is essential for calculating key kinetic parameters like the Michaelis constant (K_m) and the maximum reaction velocity (V_max).")
add_body_paragraph(doc, "Example 1: Measuring Lactate Dehydrogenase (LDH) Activity")
add_body_paragraph(doc, "LDH catalyzes the interconversion of lactate and pyruvate, using NAD⁺ as a cofactor. The reduced form, NADH, has a strong absorption peak at 340 nm, while the oxidized form, NAD⁺, does not absorb at this wavelength. By measuring the decrease in absorbance at 340 nm over time as NADH is converted to NAD⁺, the rate of the reaction can be precisely quantified. This is a classic direct assay.")
add_body_paragraph(doc, "Example 2: Measuring Alkaline Phosphatase (ALP) Activity")
add_body_paragraph(doc, "ALP is a common clinical marker for liver and bone disorders. A standard assay uses the colorless substrate p-nitrophenyl phosphate (pNPP). ALP cleaves the phosphate group, producing the yellow-colored product p-nitrophenol, which strongly absorbs light at 405 nm. By monitoring the increase in absorbance at 405 nm, the enzyme's activity can be easily and rapidly determined.")
add_body_paragraph(doc, "Importance of Wavelength Selection and Spectrum Analysis")
add_body_paragraph(doc, "Choosing the correct wavelength is the most critical step in designing a spectrophotometric assay. The ideal wavelength is the absorption maximum (λ_max) for the chromophore you wish to detect. Measuring at the λ_max offers two major advantages:")
add_body_paragraph(doc, "1. Maximum Sensitivity: At the peak of the absorption curve, the change in absorbance per unit change in concentration is greatest (dA/dc is maximal). This provides the highest possible sensitivity for detecting small changes in concentration.")
add_body_paragraph(doc, "2. Adherence to Beer-Lambert Law: At the λ_max, the absorbance gradient is minimal with respect to wavelength (dA/dλ ≈ 0), which minimizes errors arising from slight imperfections in the monochromator's wavelength setting or the use of slightly polychromatic light.")
add_body_paragraph(doc, "[Diagram 3.1: Absorption Spectrum of NADH (showing peak at 340 nm)]")
add_body_paragraph(doc, "[Diagram 3.2: Workflow of a Spectrophotometric Enzyme Assay (Blank → Reaction Mix → Time-course Absorbance Readings → Kinetic Plot)]")
add_body_paragraph(doc, "Spectrum analysis is the process of performing a full wavelength scan (e.g., from 200 nm to 800 nm) on the chromophore. This is essential for:")
add_body_paragraph(doc, "- Identifying λ_max: Confirming the wavelength of peak absorbance to optimize the assay.")
add_body_paragraph(doc, "- Validating Purity: The shape of a pure compound's spectrum is unique, so deviations can indicate the presence of contaminants.")
add_body_paragraph(doc, "- Checking for Interference: When developing a coupled enzyme assay, a spectrum analysis ensures that the chosen λ_max for the product is not overlapped by significant absorbance from the substrate or other reagents in the reaction mixture. This prevents spectroscopic interference and ensures the measured absorbance change is solely due to the enzymatic reaction of interest.")
add_body_paragraph(doc, "In summary, from the foundational Beer-Lambert Law to the advanced kinetic analysis of enzymes, spectrophotometry remains an indispensable, non-destructive, and precise tool that drives discovery in biochemistry and genomic science.")

# ===================== REFERENCES =====================
doc.add_page_break()
add_heading(doc, "References", level=1)
references = [
    "Skoog, D. A., West, D. M., Holler, F. J., & Crouch, S. R. (2018). Fundamentals of analytical chemistry (9th ed.). Cengage Learning.",
    "Harvey, D. (2020). Modern analytical chemistry. McGraw-Hill.",
    "Wilson, K., & Walker, J. (2018). Principles and techniques of biochemistry and molecular biology (8th ed.). Cambridge University Press.",
    "Berg, J. M., Tymoczko, J. L., & Stryer, L. (2019). Biochemistry (9th ed.). W. H. Freeman.",
    "Nelson, D. L., & Cox, M. M. (2017). Lehninger principles of biochemistry (7th ed.). W. H. Freeman."
]
for ref in references:
    add_body_paragraph(doc, ref, indent=True)

# ----------------------------- Save File -----------------------------
file_name = "HBB2202_Assignment2_Ramsey_Makari_Wanyonyi.docx"
doc.save(file_name)
print(f"Document saved as: {file_name}")
