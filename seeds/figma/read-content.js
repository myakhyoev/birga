// Read-only Figma Plugin API script (run with the Figma MCP tool `use_figma`) for the page
// "Content". See docs/figma-content.md.
//
// With IDS empty it lists every activity version with a hash of its fields and every other block
// with a hash of its texts. With ids of activity versions in IDS it returns their full fields.
// The hash is the same as in cmd/figma-content, so a copy of the text can be checked.
const PAGE = '404:7060';
const IDS = [];

const LANGS = { 'Oʻzbekcha': 'uz', 'Русский': 'ru', 'English': 'en' };
const LABELS = {
  uz: { 'Nomi': 'title', 'Katta gʻoya': 'main_idea', 'Tavsif': 'description', 'Osonroq varianti': 'easier', 'Qiyinroq varianti': 'harder', 'Maqsad': 'goal' },
  ru: { 'Название': 'title', 'Большая идея': 'main_idea', 'Описание': 'description', 'Проще': 'easier', 'Сложнее': 'harder', 'Цель': 'goal' },
  en: { 'Name': 'title', 'Big idea': 'main_idea', 'Description': 'description', 'Easier variant': 'easier', 'Harder variant': 'harder', 'Goal': 'goal' },
  meta: { 'Yoshdan': 'min_age', 'Yoshgacha': 'max_age', 'Daqiqa': 'minutes', 'Qiyinlik': 'difficulty', 'Chop etish': 'printable', 'Production note (not for the app)': 'note' },
};
const KEYS = ['min_age', 'max_age', 'minutes', 'difficulty',
  'title_uz', 'title_ru', 'title_en', 'main_idea_uz', 'main_idea_ru', 'main_idea_en',
  'description_uz', 'description_ru', 'description_en', 'easier_uz', 'easier_ru', 'easier_en',
  'harder_uz', 'harder_ru', 'harder_en', 'goal_uz', 'goal_ru', 'goal_en'];

const texts = (n) => n.findAllWithCriteria({ types: ['TEXT'] }).map((t) => t.characters.replace(/\r\n?|\u2028/g, '\n').trim());
const clean = (s) => s.replace(/\s*\(Pro\)$/, '');

// Two 32-bit FNV-1a runs over the UTF-16 units.
const hash = (s) => [0x811c9dc5, 0x9747b28c].map((seed) => {
  let h = seed;
  for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619);
  return (h >>> 0).toString(16).padStart(8, '0');
}).join('');

function read(version) {
  const fields = {}, extra = [];
  for (const part of version.children) {
    if (part.name !== 'Meta' && !LANGS[part.name]) {
      if ('findAllWithCriteria' in part) extra.push(...texts(part));
      else if (part.type === 'TEXT') extra.push(part.characters);
      continue;
    }
    const lang = LANGS[part.name] || 'meta';
    let key = null;
    texts(part).forEach((t, i) => {
      const label = LABELS[lang][clean(t)];
      if (label) { key = lang === 'meta' ? label : label + '_' + lang; return; }
      if (t === '' || (i === 0 && !key)) return; // empty layer or the block's heading
      if (!key) extra.push(t);
      else fields[key] = key in fields ? fields[key] + '\n[second text in this field]\n' + t : t;
    });
  }
  return { fields, extra, hash: hash(KEYS.map((k) => fields[k] || '').join('\u001f')) };
}

const page = await figma.getNodeByIdAsync(PAGE);
await figma.setCurrentPageAsync(page);
const blocks = page.children.flatMap((n) => (n.type === 'SECTION' ? n.children : [n]));
const out = { pages: figma.root.children.map((p) => p.name), activities: [], others: [] };
for (const b of blocks) {
  if (!('findAllWithCriteria' in b)) { out.others.push({ figma_id: b.id, name: b.name, hash: hash(b.name) }); continue; }
  const all = texts(b);
  const versions = b.children.filter((c) => 'children' in c && c.children.some((x) => x.name === 'Meta') && c.children.some((x) => LANGS[x.name]));
  if (all[0] !== 'ACTIVITY') { out.others.push({ figma_id: b.id, name: b.name, hash: hash(all.join('\u001f')) }); continue; }
  if (!versions.length) out.others.push({ figma_id: b.id, name: b.name + ' (activity without readable versions)', hash: hash(all.join('\u001f')) });
  for (const v of versions) {
    const r = read(v), head = { figma_id: v.id, block: b.name, version: v.name, hash: r.hash };
    if (!IDS.length) out.activities.push(head);
    else if (IDS.includes(v.id)) out.activities.push({ ...head, extra: r.extra, fields: r.fields });
  }
}
if (IDS.length) { delete out.others; delete out.pages; }
return out;
