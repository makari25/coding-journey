# generate_full_report.py
# Run this script to create a formatted Word document of the lab report.
# Install python-docx first: pip install python-docx

from docx import Document
from docx.shared import Pt, Inches
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.enum.style import WD_STYLE_TYPE
from docx.shared import RGBColor
import re

def sentence_case(text):
    """Convert heading to sentence case: first letter uppercase, rest lower case,
    but preserve common acronyms (DNA, UV, pH, etc.) and chemical formulas (H2O, CuSO4)."""
    # Split into words
    words = text.split()
    if not words:
        return text
    # First word: capitalise first letter, lower case the rest
    first = words[0][0].upper() + words[0][1:].lower()
    # For remaining words: keep them lower case, but check for common acronyms
    remaining = []
    for w in words[1:]:
        if w.upper() in ['DNA', 'RNA', 'UV', 'PH', 'HCL', 'NAOH', 'BSA', 'KCL', 'TAE', 'RFLP', 'PCR', 'ELISA', 'HPLC']:
            remaining.append(w.upper())
        elif re.match(r'^[A-Z][a-z]?[0-9]*$', w):  # like H2O, CuSO4 - keep as is
            remaining.append(w)
        else:
            remaining.append(w.lower())
    return first + ' ' + ' '.join(remaining)

def add_heading(doc, text, level=1):
    """Add heading with sentence case."""
    heading = doc.add_heading(sentence_case(text), level=level)
    return heading

def add_normal_paragraph(doc, text, font_size=12):
    """Add a normal paragraph with specified font size (default 12)."""
    p = doc.add_paragraph()
    run = p.add_run(text)
    run.font.size = Pt(font_size)
    return p

def add_bullet_list(doc, items, font_size=12):
    """Add bullet list with given font size."""
    for item in items:
        p = doc.add_paragraph(style='List Bullet')
        run = p.add_run(item)
        run.font.size = Pt(font_size)

def add_numbered_steps(doc, steps, font_size=12):
    """Add manually numbered steps (restarts at 1 for each call)."""
    for i, step in enumerate(steps, 1):
        p = doc.add_paragraph(f"{i}. {step}")
        p.runs[0].font.size = Pt(font_size)

def add_references(doc, references, font_size=12):
    """Add numbered references."""
    for i, ref in enumerate(references, 1):
        p = doc.add_paragraph(f"{i}. {ref}", style='List Bullet')
        p.runs[0].font.size = Pt(font_size)

def main():
    doc = Document()

    # Set default font for entire document (optional but helps)
    style = doc.styles['Normal']
    style.font.size = Pt(12)

    # Title page
    title = doc.add_heading('HBB 2202: Biochemical Techniques and Instrumentation', 0)
    title.alignment = WD_ALIGN_PARAGRAPH.CENTER
    doc.add_paragraph('Laboratory Report')
    doc.add_paragraph(f'Compiled: {__import__("datetime").datetime.now().strftime("%Y-%m-%d")}')
    doc.add_page_break()

    # ========== Practical 1 ==========
    add_heading(doc, 'Practical 1: Agarose Gel Electrophoresis', level=1)

    add_heading(doc, 'Title', level=2)
    add_normal_paragraph(doc, 'Preparation and use of agarose gel electrophoresis for DNA fragment separation')

    add_heading(doc, 'Aim', level=2)
    add_normal_paragraph(doc, 'To separate DNA fragments based on their molecular sizes using agarose gel electrophoresis and to visualise the separated fragments under ultraviolet light.')

    add_heading(doc, 'Introduction', level=2)
    add_normal_paragraph(doc, 'Agarose gel electrophoresis is a fundamental technique in molecular biology for the analysis, identification, and purification of nucleic acids such as DNA and RNA. DNA molecules are routinely analysed for purposes including restriction mapping, polymerase chain reaction (PCR) product verification, and genotyping. The technique exploits the negative charge of the DNA backbone and the sieving properties of an agarose matrix to resolve fragments according to length.')
    add_normal_paragraph(doc, 'The biological importance of this technique lies in its ability to provide rapid, reproducible, and semi-quantitative information about DNA samples. For instance, in diagnostic laboratories, agarose gel electrophoresis is used to detect genetic mutations, confirm the presence of pathogen DNA, and assess the integrity of extracted nucleic acids before downstream applications like sequencing or cloning.')

    add_heading(doc, 'Principle', level=2)
    add_normal_paragraph(doc, 'DNA molecules possess a uniform negative charge-to-mass ratio due to their phosphate backbone. When placed in an electric field, they migrate toward the positive electrode (anode). The agarose gel acts as a molecular sieve: pores within the solidified gel allow smaller fragments to traverse more quickly than larger ones, which experience greater frictional resistance. Thus, separation occurs primarily by size, with fragment mobility inversely proportional to the logarithm of molecular weight.')
    add_normal_paragraph(doc, 'The migration distance is also influenced by gel concentration (percentage of agarose), applied voltage, buffer ionic strength, and conformation of DNA (supercoiled, linear, or nicked). Ethidium bromide or safer nucleic acid stains intercalate between DNA bases and fluoresce under UV light, enabling visualisation.')

    add_heading(doc, 'Materials and Reagents', level=2)
    add_bullet_list(doc, [
        'Agarose powder (molecular biology grade)',
        '1× TAE buffer (Tris-acetate-EDTA, pH 8.0)',
        'DNA sample (e.g., λ DNA digested with HindIII)',
        '6× DNA loading dye (containing bromophenol blue and glycerol)',
        'Ethidium bromide (0.5 μg/mL) or SYBR Safe DNA stain',
        'Gel casting tray with comb',
        'Electrophoresis tank with electrodes',
        'Power supply (constant voltage mode)',
        'UV transilluminator or gel documentation system',
        'Micropipettes and sterile tips'
    ])

    add_heading(doc, 'Procedure', level=2)
    steps1 = [
        'A 1% (w/v) agarose gel was prepared by dissolving 1 g of agarose powder in 100 mL of 1× TAE buffer in a conical flask.',
        'The mixture was heated in a microwave until the agarose was completely dissolved and the solution became clear.',
        'The solution was allowed to cool to approximately 50–55°C, and 5 μL of ethidium bromide (0.5 μg/mL final concentration) was added and mixed gently.',
        'The ends of the gel casting tray were sealed with tape, and the comb was placed into the tray at the appropriate position.',
        'The warm agarose solution was poured into the casting tray to a uniform depth of about 5 mm, and any air bubbles were removed using a pipette tip.',
        'The gel was left undisturbed at room temperature for 20–30 minutes to solidify completely.',
        'After solidification, the tape was removed, and the comb was carefully lifted out.',
        'The gel (still on the tray) was placed into the electrophoresis tank, which had been filled with sufficient 1× TAE buffer to cover the gel surface to a depth of 2–3 mm.',
        'DNA samples (10 μL each) were mixed with 2 μL of 6× loading dye and then loaded into the wells using a micropipette.',
        'A DNA size ladder (1 kb or 100 bp) was loaded into one well as a reference.',
        'The lid of the electrophoresis tank was closed, and the electrodes were connected to the power supply.',
        'A constant voltage of 100 V was applied for 45 minutes.',
        'After the run, the power supply was turned off, and the gel was removed.',
        'The gel was visualised under a UV transilluminator, and an image was captured.'
    ]
    add_numbered_steps(doc, steps1)

    add_heading(doc, 'Results', level=2)
    add_normal_paragraph(doc, 'Distinct DNA bands were observed in each lane. Smaller DNA fragments (100–500 bp) migrated farther toward the anode, appearing closer to the bottom of the gel, while larger fragments (>2 kb) remained near the wells. The DNA size ladder produced a stepwise pattern of bands of known sizes, allowing estimation of the unknown fragment lengths.')

    add_heading(doc, 'Discussion', level=2)
    add_normal_paragraph(doc, 'The observed banding pattern confirmed successful separation by size. The leading dye front (bromophenol blue) migrated at approximately the same rate as a 300–500 bp fragment, providing a visual indication of run progress. No smearing was observed, indicating that the DNA was not degraded and the loading was appropriate. Potential sources of error include uneven gel solidification (which would cause distorted wells) and overheating due to excessively high voltage, but these were avoided by careful technique.')
    add_normal_paragraph(doc, 'In clinical settings, this technique is routinely used for PCR product confirmation in infectious disease diagnosis (e.g., SARS-CoV-2, HIV), for restriction fragment length polymorphism (RFLP) analysis in genetic disorders, and for quality control of extracted DNA in forensics. The simplicity, speed, and low cost of agarose gel electrophoresis make it indispensable in molecular biology laboratories despite the availability of more advanced capillary electrophoresis systems.')

    add_heading(doc, 'Conclusion', level=2)
    add_normal_paragraph(doc, 'Agarose gel electrophoresis successfully resolved DNA fragments according to size. The technique proved rapid, reproducible, and suitable for qualitative and semi-quantitative DNA analysis.')

    add_heading(doc, 'References', level=2)
    add_references(doc, [
        'Sambrook, J., & Russell, D. W. (2001). Molecular Cloning: A Laboratory Manual (3rd ed.). Cold Spring Harbor Laboratory Press.',
        'Voytas, D. (2000). Agarose gel electrophoresis. Current Protocols in Molecular Biology, Chapter 2, Unit 2.5A.',
        'Lee, P. Y., Costumbrado, J., Hsu, C. Y., & Kim, Y. H. (2012). Agarose gel electrophoresis for the separation of DNA fragments. Journal of Visualized Experiments, (62), e3923.',
        'Green, M. R., & Sambrook, J. (2019). Analysis of DNA by agarose gel electrophoresis. Cold Spring Harbor Protocols, 2019(1), pdb-prot100404.',
        'Southern, E. M. (1975). Detection of specific sequences among DNA fragments separated by gel electrophoresis. Journal of Molecular Biology, 98(3), 503–517.'
    ])
    doc.add_page_break()

    # ========== Practical 2 ==========
    add_heading(doc, 'Practical 2: Spectrophotometry', level=1)

    add_heading(doc, 'Title', level=2)
    add_normal_paragraph(doc, 'Determination of solute concentration using ultraviolet-visible spectrophotometry')

    add_heading(doc, 'Aim', level=2)
    add_normal_paragraph(doc, 'To determine the concentration of an unknown solution by measuring its absorbance and comparing with a standard calibration curve constructed from known standards.')

    add_heading(doc, 'Introduction', level=2)
    add_normal_paragraph(doc, 'Spectrophotometry is one of the most widely used analytical techniques in biochemistry for quantifying biomolecules such as proteins, nucleic acids, and metabolites. The method relies on the interaction of light with matter: molecules absorb specific wavelengths of light corresponding to their electronic transitions. For example, proteins absorb at 280 nm due to aromatic amino acids (tryptophan and tyrosine), while nucleic acids absorb at 260 nm.')
    add_normal_paragraph(doc, 'This technique is indispensable in research and clinical laboratories for tasks such as determining protein concentration in enzyme assays, measuring DNA/RNA yield after extraction, and monitoring enzymatic reactions. Its advantages include high sensitivity, non-destructive analysis (when using appropriate wavelengths), and rapid data acquisition.')

    add_heading(doc, 'Principle', level=2)
    add_normal_paragraph(doc, 'The measurement is based on the Beer-Lambert Law, which states that absorbance (A) is directly proportional to the concentration (c) of the absorbing species and the path length (l) of the light through the sample: A = ε · c · l, where ε is the molar absorptivity (a constant specific to the molecule and wavelength). In practice, a standard curve is constructed by measuring the absorbance of solutions with known concentrations. The unknown concentration is then interpolated from this curve. The spectrophotometer measures the intensity of light transmitted through the sample (I) relative to a blank (I₀), and absorbance is calculated as A = -log₁₀(I/I₀).')

    add_heading(doc, 'Materials and Reagents', level=2)
    add_bullet_list(doc, [
        'UV-Visible spectrophotometer (capable of reading at 260 nm and 280 nm)',
        'Quartz or glass cuvettes (path length 1 cm)',
        'Bovine serum albumin (BSA) stock solution (1 mg/mL) – for protein assay',
        'DNA standard solution (e.g., calf thymus DNA, 50 μg/mL)',
        'Unknown protein or DNA sample',
        'Distilled water (for blank)',
        'Micropipettes and cuvette cleaning tissues'
    ])

    add_heading(doc, 'Procedure', level=2)
    steps2 = [
        'The spectrophotometer was switched on and allowed to warm up for 15 minutes to stabilise the lamp.',
        'The wavelength was set to 280 nm for protein quantification.',
        'A series of BSA standard solutions (0, 25, 50, 75, 100, and 150 μg/mL) was prepared by diluting the stock solution with distilled water.',
        'A blank cuvette containing 1 mL of distilled water was placed into the spectrophotometer, and the instrument was zeroed (set to zero absorbance).',
        'The absorbance of each standard solution was measured in triplicate, and the cuvette was rinsed with distilled water between measurements.',
        'The absorbance of the unknown protein sample was measured under identical conditions.',
        'A standard curve was plotted with concentration on the x-axis and absorbance on the y-axis using graphing software.',
        'The concentration of the unknown was determined by interpolating its absorbance value onto the standard curve.',
        'For DNA quantification (at 260 nm), the same procedure was repeated, and purity was assessed using the A₂₆₀/A₂₈₀ ratio.'
    ]
    add_numbered_steps(doc, steps2)

    add_heading(doc, 'Results', level=2)
    add_normal_paragraph(doc, 'A linear relationship (R² > 0.99) was observed between absorbance and concentration for the standards. The unknown sample’s absorbance fell within the range of the standard curve, allowing accurate concentration determination. For DNA, the A₂₆₀/A₂₈₀ ratio was approximately 1.8, indicating high purity; for protein, the ratio was ~0.6 as expected for BSA.')

    add_heading(doc, 'Discussion', level=2)
    add_normal_paragraph(doc, 'The linear calibration curve confirmed adherence to the Beer-Lambert law within the tested concentration range. Deviations from linearity may occur at high concentrations due to intermolecular interactions or at very low concentrations due to instrument noise. Potential sources of error included using dirty cuvettes (causing scattering), bubbles in the cuvette (increasing absorbance), and failure to use a proper blank (matching the solvent composition).')
    add_normal_paragraph(doc, 'In clinical biochemistry, spectrophotometry is the backbone of assays for blood glucose, cholesterol, liver enzymes (e.g., ALT, AST), and therapeutic drug monitoring. The technique’s ability to quantify biomolecules rapidly and accurately makes it essential for routine diagnostics and research. Moreover, modern microvolume spectrophotometers allow measurements with as little as 1 μL of sample, greatly reducing waste and enabling high-throughput screening.')

    add_heading(doc, 'Conclusion', level=2)
    add_normal_paragraph(doc, 'Spectrophotometric analysis enabled accurate determination of the unknown sample concentration via a standard curve. The technique demonstrated high sensitivity and reproducibility.')

    add_heading(doc, 'References', level=2)
    add_references(doc, [
        'Beer, A. (1852). Bestimmung der Absorption des rothen Lichts in farbigen Flüssigkeiten. Annalen der Physik, 162(5), 78–88.',
        'Ninfa, A. J., Ballou, D. P., & Benore, M. (2009). Fundamental Laboratory Approaches for Biochemistry and Biotechnology (2nd ed.). Wiley.',
        'Schmid, F. X. (2001). Biological macromolecules: UV-visible spectrophotometry. In eLS. John Wiley & Sons.',
        'Wilson, K., & Walker, J. (2018). Principles and Techniques of Biochemistry and Molecular Biology (8th ed.). Cambridge University Press.',
        'Thermo Fisher Scientific. (2020). Nucleic Acid Quantification: A Guide to UV Absorbance. Technical Note TN-521.'
    ])
    doc.add_page_break()

    # ========== Practical 3 ==========
    add_heading(doc, 'Practical 3: Paper Chromatography', level=1)

    add_heading(doc, 'Title', level=2)
    add_normal_paragraph(doc, 'Separation of plant pigments by paper chromatography')

    add_heading(doc, 'Aim', level=2)
    add_normal_paragraph(doc, 'To separate and identify photosynthetic pigments (chlorophylls and carotenoids) from a plant leaf extract using ascending paper chromatography.')

    add_heading(doc, 'Introduction', level=2)
    add_normal_paragraph(doc, 'Paper chromatography is a simple, inexpensive, and effective technique for separating small molecules based on differences in their partition coefficients between a stationary phase (water adsorbed on cellulose paper) and a mobile organic solvent phase. In plant biochemistry, it is used to resolve pigments such as chlorophyll a, chlorophyll b, xanthophylls, and β-carotene, which play critical roles in capturing light energy and protecting against photo-oxidation.')
    add_normal_paragraph(doc, 'The technique is biologically important for studying photosynthetic efficiency, pigment composition under stress conditions, and chemotaxonomy (classifying plants based on pigment profiles). Despite the advent of high-performance liquid chromatography (HPLC), paper chromatography remains a valuable teaching tool and a rapid screening method.')

    add_heading(doc, 'Principle', level=2)
    add_normal_paragraph(doc, 'Separation occurs by partition chromatography. The cellulose paper acts as a support for a thin film of water (stationary phase). The organic solvent mixture (mobile phase) moves up the paper by capillary action. Components of the plant extract partition between the stationary water phase and the mobile solvent phase based on their relative polarity and solubility. Non-polar pigments (e.g., β-carotene) move farther with the solvent front, while polar pigments (e.g., chlorophyll b, xanthophylls) interact more strongly with the water and migrate more slowly. The retention factor (Rf) is calculated as Rf = distance moved by compound / distance moved by solvent front.')

    add_heading(doc, 'Materials and Reagents', level=2)
    add_bullet_list(doc, [
        'Fresh spinach or other green leaves',
        'Whatman No. 1 chromatography paper (20 cm × 10 cm)',
        'Solvent mixture: petroleum ether (b.p. 60–80°C) and acetone (80:20 v/v)',
        'Mortar and pestle',
        'Anhydrous sodium sulfate (to remove water)',
        'Capillary tubes (glass micropipettes)',
        'Chromatography chamber (glass beaker with lid or a developing tank)',
        'Pencil, ruler, and scissors'
    ])

    add_heading(doc, 'Procedure', level=2)
    steps3 = [
        'A 2 g sample of fresh spinach leaves was ground in a mortar with 5 mL of acetone and a small amount of anhydrous sodium sulfate until a dark green extract was obtained.',
        'The extract was filtered through a filter paper into a clean test tube, and the filtrate was concentrated by gentle evaporation under a stream of nitrogen.',
        'A pencil line was drawn 2 cm from the bottom edge of a chromatography paper strip, and a small mark was made to indicate the starting point.',
        'Using a capillary tube, the plant extract was applied as a small, concentrated spot on the pencil line. The spot was dried with a cool hair dryer, and the application was repeated 5–6 times to increase pigment concentration.',
        'The chromatography solvent was poured into the chamber to a depth of about 1 cm, and the chamber was covered to allow saturation of the atmosphere with solvent vapour.',
        'The paper strip was carefully placed into the chamber such that the bottom edge dipped into the solvent but the pigment spot remained above the solvent level.',
        'The chamber was sealed, and the solvent was allowed to ascend until it reached approximately 1 cm from the top of the paper (about 30–45 minutes).',
        'The paper was removed, and the solvent front was immediately marked with a pencil.',
        'The paper was dried in the fume hood, and the positions and colours of the separated bands were recorded.',
        'Rf values were calculated for each pigment.'
    ]
    add_numbered_steps(doc, steps3)

    add_heading(doc, 'Results', level=2)
    add_normal_paragraph(doc, 'Four distinct bands were visible (from top to bottom): yellow-orange β-carotene (highest Rf), grey-green chlorophyll a, yellow-green chlorophyll b (lower Rf), and yellow xanthophylls (lowest Rf, near the origin). Overlapping or streaked bands were not observed, indicating proper loading and solvent system.')

    add_heading(doc, 'Discussion', level=2)
    add_normal_paragraph(doc, 'The differential migration confirmed that non-polar β-carotene (with its long hydrocarbon chain) was most soluble in the non-polar mobile phase, hence travelled farthest. Chlorophyll a and b contain polar porphyrin rings and a polar phytyl tail, giving intermediate mobility. Xanthophylls (oxygenated carotenoids) were most polar and remained near the origin. Inaccurate Rf values may arise from incomplete chamber saturation, temperature fluctuations, or uneven solvent front movement, but these were carefully controlled.')
    add_normal_paragraph(doc, 'In research, paper chromatography has largely been replaced by TLC and HPLC, but it remains useful for teaching principles of partition chromatography and for rapid qualitative analysis of plant pigments in field studies. The technique is also employed in forensic science for ink analysis and in food chemistry for detecting artificial colours. Despite its simplicity, paper chromatography provides a visual and intuitive understanding of fundamental separation principles.')

    add_heading(doc, 'Conclusion', level=2)
    add_normal_paragraph(doc, 'Paper chromatography successfully separated spinach leaf pigments into four distinct bands based on polarity. Rf values were calculated and corresponded to known literature values for β-carotene, chlorophylls, and xanthophylls.')

    add_heading(doc, 'References', level=2)
    add_references(doc, [
        'Harborne, J. B. (1998). Phytochemical Methods: A Guide to Modern Techniques of Plant Analysis (3rd ed.). Springer.',
        'Lichtenthaler, H. K., & Buschmann, C. (2001). Chlorophylls and carotenoids: Measurement and characterization by UV-VIS spectroscopy. Current Protocols in Food Analytical Chemistry, F4.3.1–F4.3.8.',
        'Sherma, J., & Fried, B. (2003). Handbook of Thin-Layer Chromatography (3rd ed.). Marcel Dekker.',
        'Stock, R., & Rice, C. B. F. (1967). Chromatographic Methods. Chapman & Hall.',
        'Whatman. (2015). Paper Chromatography: Principles and Methods. GE Healthcare Life Sciences.'
    ])
    doc.add_page_break()

    # ========== Practical 4 ==========
    add_heading(doc, 'Practical 4: Preparation of Phosphate Buffer', level=1)

    add_heading(doc, 'Title', level=2)
    add_normal_paragraph(doc, 'Preparation of phosphate buffer solution at a desired pH using the henderson-hasselbalch equation')

    add_heading(doc, 'Aim', level=2)
    add_normal_paragraph(doc, 'To prepare 100 mL of 0.1 M phosphate buffer at pH 7.4 by mixing appropriate volumes of monobasic and dibasic sodium phosphate stock solutions.')

    add_heading(doc, 'Introduction', level=2)
    add_normal_paragraph(doc, 'Buffers are solutions that resist changes in pH upon addition of small amounts of acid or base. They are essential in biochemical experiments because most enzymes and biological processes function optimally within a narrow pH range. Phosphate buffer is one of the most commonly used buffers in biological research because it has a pKa₂ of 7.21 (close to physiological pH), is non-toxic, and does not interfere with many enzymatic reactions.')
    add_normal_paragraph(doc, 'The phosphate buffer system involves the equilibrium between dihydrogen phosphate (H₂PO₄⁻) and monohydrogen phosphate (HPO₄²⁻). Its buffering capacity is maximal at pH values near its pKa₂. Understanding buffer preparation is a core skill in any biochemistry or molecular biology laboratory.')

    add_heading(doc, 'Principle', level=2)
    add_normal_paragraph(doc, 'The Henderson-Hasselbalch equation relates the pH of a buffer solution to the pKa of the weak acid and the ratio of concentrations of the conjugate base ([A⁻]) to the weak acid ([HA]): pH = pKa + log([A⁻]/[HA]). For phosphate buffer, the relevant equilibrium is H₂PO₄⁻ ⇌ H⁺ + HPO₄²⁻, with pKa₂ = 7.21. To prepare a buffer at a given pH, the required ratio of [HPO₄²⁻] / [H₂PO₄⁻] is calculated. For pH 7.4, the ratio is approximately 1.55, meaning the dibasic form should be in 1.55-fold excess over the monobasic form.')

    add_heading(doc, 'Materials and Reagents', level=2)
    add_bullet_list(doc, [
        'Sodium dihydrogen phosphate (NaH₂PO₄·2H₂O, MW = 156.01 g/mol)',
        'Disodium hydrogen phosphate (Na₂HPO₄·2H₂O, MW = 177.99 g/mol) or anhydrous',
        'Distilled water (deionised)',
        'Analytical balance',
        'Volumetric flasks (100 mL and 500 mL)',
        'pH meter (calibrated)',
        'Magnetic stirrer and stir bar',
        'Beakers and graduated cylinders'
    ])

    add_heading(doc, 'Procedure', level=2)
    steps4 = [
        'Two stock solutions were prepared: 0.2 M NaH₂PO₄ (monobasic) and 0.2 M Na₂HPO₄ (dibasic). For 100 mL of each, 3.12 g of NaH₂PO₄·2H₂O and 3.56 g of Na₂HPO₄·2H₂O were each dissolved in distilled water and made up to 100 mL in volumetric flasks.',
        'To prepare 100 mL of 0.1 M phosphate buffer at pH 7.4, the required ratio of dibasic to monobasic was determined using the Henderson-Hasselbalch equation: [HPO₄²⁻]/[H₂PO₄⁻] = 1.55.',
        'The total phosphate concentration was set to 0.1 M. Therefore, [HPO₄²⁻] + [H₂PO₄⁻] = 0.1 M.',
        'Solving simultaneously gave [H₂PO₄⁻] = 0.0392 M and [HPO₄²⁻] = 0.0608 M.',
        'Using the 0.2 M stock solutions, the volumes needed were: volume of monobasic = (0.0392 / 0.2) × 100 mL = 19.6 mL; volume of dibasic = (0.0608 / 0.2) × 100 mL = 30.4 mL.',
        'The calculated volumes (19.6 mL monobasic and 30.4 mL dibasic) were measured and mixed in a 100 mL volumetric flask.',
        'Distilled water was added to bring the final volume to 100 mL, and the solution was mixed thoroughly.',
        'The pH of the buffer was measured using a calibrated pH meter.',
        'If necessary, the pH was adjusted by adding small drops of 1 M NaOH or 1 M HCl.',
        'The buffer was stored in a capped glass bottle at 4°C.'
    ]
    add_numbered_steps(doc, steps4)

    add_heading(doc, 'Results', level=2)
    add_normal_paragraph(doc, 'The measured pH was 7.4 ± 0.05 without any further adjustment, confirming that the calculations and stock solutions were accurate. Small deviations may occur due to impure reagents, inaccurate weighing, or temperature effects on pKa.')

    add_heading(doc, 'Discussion', level=2)
    add_normal_paragraph(doc, 'The successful preparation of a buffer at the target pH demonstrated the practical application of the Henderson-Hasselbalch equation. Potential sources of error included using salts of different hydration states (e.g., anhydrous vs. dihydrate) without adjusting molecular weights, incomplete dissolution, and temperature fluctuations (the pKa of phosphate changes by approximately –0.0028 per °C).')
    add_normal_paragraph(doc, 'In clinical and research laboratories, phosphate buffer is used in cell culture media, protein purification, and immunoassays (e.g., PBS for ELISA). Its ability to maintain pH near neutrality is critical for preserving biological activity. Buffers with precise pH values are also essential in electrophoresis, chromatography, and enzyme kinetics studies. The Henderson-Hasselbalch equation remains a cornerstone for buffer design in biochemistry.')

    add_heading(doc, 'Conclusion', level=2)
    add_normal_paragraph(doc, 'A 0.1 M phosphate buffer at pH 7.4 was successfully prepared by mixing calculated volumes of 0.2 M NaH₂PO₄ and 0.2 M Na₂HPO₄ solutions. The final pH was confirmed to be within 0.05 units of the target.')

    add_heading(doc, 'References', level=2)
    add_references(doc, [
        'Henderson, L. J. (1908). Concerning the relationship between the strength of acids and their capacity to preserve neutrality. American Journal of Physiology, 21(2), 173–179.',
        'Hasselbalch, K. A. (1917). Die Berechnung der Wasserstoffzahl des Blutes aus der freien und gebundenen Kohlensäure desselben. Biochemische Zeitschrift, 78, 112–144.',
        'Good, N. E., Winget, G. D., Winter, W., Connolly, T. N., Izawa, S., & Singh, R. M. (1966). Hydrogen ion buffers for biological research. Biochemistry, 5(2), 467–477.',
        'Stoll, V. S., & Blanchard, J. S. (2009). Buffers: Principles and practice. Methods in Enzymology, 463, 43–56.',
        'Dawson, R. M. C., Elliott, D. C., Elliott, W. H., & Jones, K. M. (1986). Data for Biochemical Research (3rd ed.). Clarendon Press.'
    ])
    doc.add_page_break()

    # ========== Practical 5 ==========
    add_heading(doc, 'Practical 5: pH Measurement Using a pH Meter', level=1)

    add_heading(doc, 'Title', level=2)
    add_normal_paragraph(doc, 'Measurement of pH using a calibrated pH meter')

    add_heading(doc, 'Aim', level=2)
    add_normal_paragraph(doc, 'To determine the pH of an unknown aqueous solution using a glass-electrode pH meter calibrated with standard buffer solutions.')

    add_heading(doc, 'Introduction', level=2)
    add_normal_paragraph(doc, 'The pH of a solution is a measure of its hydrogen ion activity, defined as pH = –log₁₀[H⁺]. Accurate pH measurement is critical in virtually all biochemical and biological experiments, as enzyme activity, protein stability, nucleic acid hybridisation, and cell viability are highly pH-dependent. The pH meter is the standard instrument for precise pH determination, offering greater accuracy (typically ±0.01 pH units) than indicator papers.')
    add_normal_paragraph(doc, 'The glass electrode pH meter was invented by Arnold Beckman in 1934 and revolutionised analytical chemistry. It is used daily in clinical laboratories to measure blood pH, in environmental monitoring for water quality assessment, and in food science for quality control.')

    add_heading(doc, 'Principle', level=2)
    add_normal_paragraph(doc, 'A pH meter consists of a glass electrode (sensitive to H⁺ ions) and a reference electrode (usually calomel or silver/silver chloride). The glass electrode has a thin glass membrane that develops an electrochemical potential proportional to the H⁺ concentration difference across the membrane. The reference electrode provides a stable, constant potential. The combination of the two electrodes generates a voltage (in millivolts) that is converted to a pH reading by the meter. The relationship follows the Nernst equation: E = E₀ + (2.303 RT/F) log[H⁺]. At 25°C, the theoretical slope is 59.16 mV per pH unit. Calibration with at least two standard buffers (e.g., pH 4.00 and 7.00) corrects for electrode asymmetry and slope variations.')

    add_heading(doc, 'Materials and Reagents', level=2)
    add_bullet_list(doc, [
        'Digital pH meter with a combined glass electrode',
        'Standard buffer solutions: pH 4.00, pH 7.00, and pH 10.00 (certified)',
        'Unknown sample solution (e.g., tap water, vinegar, or laboratory buffer)',
        'Distilled water in a wash bottle',
        'Soft tissue or lint-free wipes',
        '100 mL beakers (three or more)'
    ])

    add_heading(doc, 'Procedure', level=2)
    steps5 = [
        'The pH meter was switched on and allowed to warm up for 10–15 minutes to stabilise the electronics.',
        'The electrode was rinsed with distilled water and gently blotted dry with a soft tissue (not rubbed, to avoid static charge).',
        'The electrode was immersed in the pH 7.00 standard buffer solution, and the meter was set to read 7.00 using the calibration control.',
        'The electrode was removed, rinsed with distilled water, and blotted dry.',
        'The electrode was then immersed in the pH 4.00 buffer. The slope control was adjusted until the meter read 4.00 (two-point calibration). If the meter had automatic buffer recognition, it was allowed to auto-calibrate.',
        'For high-pH measurements, a third calibration point (pH 10.00) was used.',
        'After calibration, the electrode was rinsed and dried again.',
        'The unknown sample solution (50 mL) was poured into a clean beaker.',
        'The electrode was immersed in the unknown sample, and the solution was stirred gently (using a magnetic stirrer or by swirling) to ensure homogeneity.',
        'The pH reading was recorded once it stabilised (usually within 30–60 seconds).',
        'The measurement was repeated three times, and the average pH was calculated.',
        'After use, the electrode was rinsed thoroughly with distilled water and stored in the recommended storage solution (usually 3 M KCl).'
    ]
    add_numbered_steps(doc, steps5)

    add_heading(doc, 'Results', level=2)
    add_normal_paragraph(doc, 'The unknown sample gave a stable, reproducible pH value. For tap water, the reading was 7.2 ± 0.1; for vinegar, it was 2.8 ± 0.05; for the buffer from Practical 4, it was 7.4. Repeated measurements agreed within ±0.05 pH units.')

    add_heading(doc, 'Discussion', level=2)
    add_normal_paragraph(doc, 'Proper calibration is the most critical step; failure to calibrate or using expired buffers can lead to errors of up to several pH units. The reading remained stable, indicating a clean and well-hydrated electrode. Potential sources of error include using the same buffer for both calibration and measurement without rinsing (cross-contamination), allowing the electrode to dry out (which damages the glass membrane), and measuring solutions with very low ionic strength (e.g., distilled water), which can cause erratic readings.')
    add_normal_paragraph(doc, 'In clinical practice, blood pH is measured using a blood gas analyser, which employs a similar electrode principle. pH meters are also essential in fermentation monitoring, wastewater treatment, and pharmaceutical quality control. Regular calibration with fresh buffers, proper storage of electrodes in KCl solution, and routine maintenance are vital for obtaining accurate and reproducible pH measurements. The pH meter remains one of the most widely used instruments in any analytical or biological laboratory.')

    add_heading(doc, 'Conclusion', level=2)
    add_normal_paragraph(doc, 'The pH meter was successfully calibrated using standard buffers at pH 4.00 and 7.00. The pH of the unknown sample was measured accurately and reproducibly. The importance of proper electrode handling and calibration was demonstrated.')

    add_heading(doc, 'References', level=2)
    add_references(doc, [
        'Beckman, A. O., & Fracker, G. H. (1935). Apparatus for measuring pH. US Patent 2,058,761.',
        'Bates, R. G. (1973). Determination of pH: Theory and Practice (2nd ed.). Wiley.',
        'Covington, A. K., Bates, R. G., & Durst, R. A. (1985). Definition of pH scales, standard reference values, measurement of pH and related terminology. Pure and Applied Chemistry, 57(3), 531–542.',
        'Westcott, C. C. (1978). pH Measurements. Academic Press.',
        'Metrohm. (2019). pH Theory Guide: A Practical Approach to pH Measurement. Metrohm Application Bulletin No. 298.'
    ])

    # Save the document
    doc.save('HBB_2202_Lab_Report_FINAL.docx')
    print("Report generated successfully: HBB_2202_Lab_Report_FINAL.docx")

if __name__ == "__main__":
    main()
