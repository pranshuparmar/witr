# Draws witr's name for the top of the README, docs/images/witr.svg, as outlines,
# so that it looks the same without the font. It needs the font, JetBrains Mono
# ExtraBold (https://www.jetbrains.com/lp/mono), and fontTools:
#
#	pip install fonttools
#	python3 docs/scripts/readme-images/wordmark.py JetBrainsMono-ExtraBold.ttf
import pathlib, sys
from fontTools.ttLib import TTFont
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
f=TTFont(sys.argv[1]); gs=f.getGlyphSet(); cm=f.getBestCmap(); upm=f['head'].unitsPerEm
def path(s,x,base,size,track=0):
    k=size/upm; p=SVGPathPen(gs, ntos=lambda v: ('%.1f'%v).rstrip('0').rstrip('.'))
    for ch in s:
        g=gs[cm[ord(ch)]]; g.draw(TransformPen(p,(k,0,0,-k,x,base))); x+=g.width*k+track
    return p.getCommands(), x
word,x=path('witr',100,67,76,-1)
icon,_=path('>',19,55.5,40); W=round(x+4)
svg=f'''<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="84" viewBox="0 0 {W} 84" role="img" aria-label="witr"><defs><linearGradient id="g" gradientUnits="userSpaceOnUse" x1="96" y1="0" x2="{W}" y2="0"><stop stop-color="#2da44e"/><stop offset="1" stop-color="#1b8fa6"/></linearGradient></defs><rect x="5" y="5" width="74" height="74" rx="17" fill="#0d1117" stroke="#2da44e" stroke-width="3"/><path d="{icon}" fill="#7ee787"/><path d="M43 57h19" stroke="#7ee787" stroke-width="5" stroke-linecap="round"/><path d="{word}" fill="url(#g)"/></svg>
'''
(pathlib.Path(__file__).resolve().parents[2]/'images'/'witr.svg').write_text(svg)
