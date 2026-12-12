# How the bundled fonts were made (fontTools 4.x, run with the system python). Sources: github.com/google/fonts, SIL OFL 1.1.
#   ofl/cinzel/Cinzel[wght].ttf          -> Cinzel-SemiBold.ttf (wght 600), Cinzel-Bold.ttf (wght 700) via the instancer:
#     python3 -m fontTools.varLib.instancer "Cinzel[wght].ttf" wght=600 -o Cinzel-SemiBold.ttf
#   ofl/firasans/FiraSans-{Regular,Medium,SemiBold}.ttf used as is.
#   Fira Figures: Fira Sans with the tabular digits (zero.tf .. nine.tf) mapped into the cmap, renamed so it is a separate
#   family. Slint's Text has no OpenType feature switch (no font-feature-settings / tnum), so the feature is baked in.
from fontTools.ttLib import TTFont

DIGITS = ["zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"]
for src, style in [("FiraSans-Regular.ttf", "Regular"), ("FiraSans-SemiBold.ttf", "SemiBold")]:
    t = TTFont(src)
    for table in t["cmap"].tables:
        for d, name in zip("0123456789", DIGITS):
            if ord(d) in table.cmap:
                table.cmap[ord(d)] = name + ".tf"
    for rec in t["name"].names:
        if rec.nameID in (1, 16):
            rec.string = "Fira Figures"
        if rec.nameID == 4:
            rec.string = "Fira Figures " + style
        if rec.nameID == 6:
            rec.string = "FiraFigures-" + style
    t.save(f"FiraFigures-{style}.ttf")
