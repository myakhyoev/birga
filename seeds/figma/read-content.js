// Read-only Figma Plugin API script (run with the Figma MCP tool `use_figma`) for the page
// "Content". See docs/figma-content.md.
//
// With IDS empty it lists every item (activity version, tip, short read) with a hash of its fields
// and every other block with a hash of its texts. With item ids in IDS it returns their full fields.
// The hash is the same as in cmd/figma-content, so a copy of the text can be checked.
const PAGE = '404:7060';
const IDS = [];

const LANGS = { 'Oʻzbekcha': 'uz', 'Русский': 'ru', 'English': 'en' };
const META = { 'Link': 'link', 'Source': 'source', 'Access': 'access' };
const READ = { 'Title': 'title', 'Text': 'body', 'Linked word': 'linked_word' };
// First text of a block -> kind of its items, their labels and the order in which fields are hashed.
const KINDS = {
  ACTIVITY: {
    kind: 'activity',
    uz: { 'Nomi': 'title', 'Katta gʻoya': 'main_idea', 'Tavsif': 'description', 'Osonroq varianti': 'easier', 'Qiyinroq varianti': 'harder', 'Maqsad': 'goal' },
    ru: { 'Название': 'title', 'Большая идея': 'main_idea', 'Описание': 'description', 'Проще': 'easier', 'Сложнее': 'harder', 'Цель': 'goal' },
    en: { 'Name': 'title', 'Big idea': 'main_idea', 'Description': 'description', 'Easier variant': 'easier', 'Harder variant': 'harder', 'Goal': 'goal' },
    meta: { 'Yoshdan': 'min_age', 'Yoshgacha': 'max_age', 'Daqiqa': 'minutes', 'Qiyinlik': 'difficulty', 'Chop etish': 'printable', 'Production note (not for the app)': 'note' },
    first: ['min_age', 'max_age', 'minutes', 'difficulty'], texts: ['title', 'main_idea', 'description', 'easier', 'harder', 'goal'],
  },
  TIPS: { kind: 'tip', uz: { 'Matn': 'text' }, ru: { 'Текст': 'text' }, en: { 'Text': 'text' }, meta: META, first: ['source', 'link'], texts: ['text'] },
  READS: { kind: 'read', uz: READ, ru: READ, en: READ, meta: META, first: ['access', 'link'], texts: ['title', 'body', 'linked_word'] },
};
const keys = (k) => [...k.first, ...k.texts.flatMap((t) => [t + '_uz', t + '_ru', t + '_en'])];

const texts = (n) => n.findAllWithCriteria({ types: ['TEXT'] }).map((t) => t.characters.replace(/\r\n?|\u2028/g, '\n').trim());
const clean = (s) => s.replace(/\s*\(Pro\)$/, '');

// Two 32-bit FNV-1a runs over the UTF-16 units.
const hash = (s) => [0x811c9dc5, 0x9747b28c].map((seed) => {
  let h = seed;
  for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619);
  return (h >>> 0).toString(16).padStart(8, '0');
}).join('');

function read(kind, version) {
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
      const label = kind[lang][clean(t)];
      if (label) { key = lang === 'meta' ? label : label + '_' + lang; return; }
      if (t === '' || (i === 0 && !key)) return; // empty layer or the block's heading
      if (!key) extra.push(t);
      else fields[key] = key in fields ? fields[key] + '\n[second text in this field]\n' + t : t;
    });
  }
  return { fields, extra, hash: hash(keys(kind).map((k) => fields[k] || '').join('\u001f')) };
}

const page = await figma.getNodeByIdAsync(PAGE);
await figma.setCurrentPageAsync(page);
const blocks = page.children.flatMap((n) => (n.type === 'SECTION' ? n.children : [n]));
const out = { pages: figma.root.children.map((p) => p.name), items: [], others: [] };
for (const b of blocks) {
  if (!('findAllWithCriteria' in b)) { out.others.push({ figma_id: b.id, name: b.name, hash: hash(b.name) }); continue; }
  const all = texts(b);
  const items = b.children.filter((c) => 'children' in c && c.children.some((x) => x.name === 'Meta') && c.children.some((x) => LANGS[x.name]));
  const kind = KINDS[all[0]];
  if (!kind || !items.length) { out.others.push({ figma_id: b.id, name: b.name, hash: hash(all.join('\u001f')) }); continue; }
  for (const c of b.children) {
    if ('findAllWithCriteria' in c && !items.includes(c)) out.others.push({ figma_id: c.id, name: b.name + ' > ' + c.name + ' (unreadable part)', hash: hash(texts(c).join('\u001f')) });
  }
  for (const v of items) {
    const r = read(kind, v), head = { figma_id: v.id, kind: kind.kind, block: b.name, version: v.name, hash: r.hash };
    if (!IDS.length) out.items.push(head);
    else if (IDS.includes(v.id)) out.items.push({ ...head, extra: r.extra, fields: r.fields });
  }
}
if (IDS.length) { delete out.others; delete out.pages; }
return out;
