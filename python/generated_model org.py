from pptx import Presentation
from pptx.util import Inches, Pt
from pptx.enum.text import PP_ALIGN
from pptx.dml.color import RGBColor

# Data: list of tuples (abbreviation, full_meaning, function)
abbreviations_data = [
    ("CDK", "Cyclin-dependent kinase", "Regulates cell cycle progression; conserved from yeast to humans."),
    ("Cdc2", "Cell division cycle 2", "Fission yeast (S. pombe) gene encoding CDK; Nobel Prize discovery."),
    ("Cdc28", "Cell division cycle 28", "Budding yeast (S. cerevisiae) CDK ortholog; controls G1/S transition."),
    ("CDK1", "Cyclin-dependent kinase 1", "Human ortholog of Cdc2/Cdc28; rescues yeast mutants; cancer drug target."),
    ("ALS", "Amyotrophic lateral sclerosis", "Neurodegenerative disease; linked to UNC13A variants from cross-model studies."),
    ("UNC13A", "Unc-13 homolog A", "Synaptic vesicle priming protein; mutations cause ALS risk."),
    ("CRISPR", "Clustered Regularly Interspaced Short Palindromic Repeats", "Gene editing tool; works across yeast, worm, fish, mouse, human cells."),
    ("ENU", "Ethylnitrosourea", "Chemical mutagen; used in zebrafish forward genetic screens (e.g., nkx2.5)."),
    ("IFT", "Intraflagellar transport", "Protein trafficking along cilia; discovered in Chlamydomonas, conserved in ciliopathies."),
    ("BBS", "Bardet-Biedl syndrome", "Ciliopathy with obesity, retinal degeneration; genes studied in worm, fish, mouse."),
    ("SYNGAP1", "Synaptic Ras GTPase-activating protein 1", "Intellectual disability/autism gene; mechanism conserved from fly to human."),
    ("LTP", "Long-term potentiation", "Synaptic plasticity; impaired in mouse Syngap1 knockouts."),
    ("iPSC", "Induced pluripotent stem cell", "Patient-derived neurons for disease modelling and drug screening."),
    ("KO", "Knockout", "Genetic null mutant; used in mouse, zebrafish, worm to study gene function."),
    ("gRNA", "guide RNA", "Directs CRISPR-Cas9 to target DNA; species-specific design required."),
    ("EM", "Electron microscopy", "High-resolution imaging; used in C. elegans to count synaptic vesicles."),
    ("S. cerevisiae", "Saccharomyces cerevisiae", "Budding yeast; model for cell cycle, DNA repair, secretion."),
    ("S. pombe", "Schizosaccharomyces pombe", "Fission yeast; model for cell cycle control (Cdc2)."),
    ("C. elegans", "Caenorhabditis elegans", "Nematode; invariant lineage, apoptosis, synapse biology."),
    ("D. melanogaster", "Drosophila melanogaster", "Fruit fly; developmental genetics, behaviour, apoptosis regulation."),
    ("D. rerio", "Danio rerio", "Zebrafish; vertebrate development, forward genetics, live imaging."),
    ("M. musculus", "Mus musculus", "Mouse; mammalian physiology, conditional knockouts, disease models."),
    ("RAD52", "Radiation sensitive 52", "Yeast DNA repair gene; defined homologous recombination pathway."),
    ("BRCA2", "Breast cancer gene 2", "Human ortholog of yeast repair genes; mouse KO shows tumour susceptibility."),
    ("CED-3", "Cell death abnormality gene 3", "C. elegans pro-apoptotic caspase; human ortholog is Caspase-9."),
    ("CED-4", "Cell death abnormality gene 4", "C. elegans Apaf-1 ortholog; activates CED-3."),
    ("CED-9", "Cell death abnormality gene 9", "C. elegans anti-apoptotic Bcl-2 ortholog."),
    ("APAF-1", "Apoptotic protease activating factor-1", "Human CED-4 ortholog; activates caspase-9."),
    ("BCL-2", "B-cell lymphoma 2", "Human CED-9 ortholog; anti-apoptotic protein."),
    ("BAX/BAK", "BCL-2-associated X protein / BCL-2 antagonist killer", "Pro-apoptotic effectors; present in mammals and flies, absent in worms."),
    ("modENCODE", "model organism Encyclopedia of DNA Elements", "Comparative epigenomics project for worm, fly, mouse.")
]

# Create presentation
prs = Presentation()

# --- Title Slide ---
slide_layout = prs.slide_layouts[0]  # Title slide layout
slide = prs.slides.add_slide(slide_layout)
title = slide.shapes.title
subtitle = slide.placeholders[1]
title.text = "Abbreviations in Model Organism Genomics"
subtitle.text = "Full Meanings and Functions\n\nSenior Genomic Scientist"

# --- Content Slides (one per abbreviation) ---
# Use a blank layout for more control
blank_layout = prs.slide_layouts[6]  # Blank layout

for abbr, full, func in abbreviations_data:
    slide = prs.slides.add_slide(blank_layout)
    
    # Add title (abbreviation)
    title_box = slide.shapes.add_textbox(Inches(0.5), Inches(0.5), Inches(9), Inches(1))
    title_frame = title_box.text_frame
    title_frame.text = abbr
    title_para = title_frame.paragraphs[0]
    title_para.font.size = Pt(44)
    title_para.font.bold = True
    title_para.font.color.rgb = RGBColor(0, 0, 128)  # Dark blue
    
    # Add "Full Meaning:" label and value
    meaning_box = slide.shapes.add_textbox(Inches(0.5), Inches(1.5), Inches(9), Inches(1))
    meaning_frame = meaning_box.text_frame
    meaning_frame.text = "Full Meaning:"
    meaning_para = meaning_frame.paragraphs[0]
    meaning_para.font.size = Pt(24)
    meaning_para.font.bold = True
    
    meaning_frame.add_paragraph()
    meaning_para2 = meaning_frame.paragraphs[1]
    meaning_para2.text = full
    meaning_para2.font.size = Pt(20)
    meaning_para2.space_before = Pt(6)
    
    # Add "Function:" label and value
    func_box = slide.shapes.add_textbox(Inches(0.5), Inches(3.0), Inches(9), Inches(2))
    func_frame = func_box.text_frame
    func_frame.text = "Function:"
    func_para = func_frame.paragraphs[0]
    func_para.font.size = Pt(24)
    func_para.font.bold = True
    
    func_frame.add_paragraph()
    func_para2 = func_frame.paragraphs[1]
    func_para2.text = func
    func_para2.font.size = Pt(20)
    func_para2.space_before = Pt(6)

# Save the file
output_file = "abbreviations.pptx"
prs.save(output_file)
print(f"Presentation saved as '{output_file}'")
