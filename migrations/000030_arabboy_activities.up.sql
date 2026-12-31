-- Content source 'arabboy' and the 21 activities written by Arabboy: week 1, "Understanding
-- feelings", 7 days with one activity each for ages 2-3, 4-6 and 7-10. The texts are copied
-- unchanged from the Figma page "Content" (404:7060) in Uzbek, Russian and English.
ALTER TABLE activities DROP CONSTRAINT activities_source_chk,
    ADD CONSTRAINT activities_source_chk CHECK (source IN ('test', 'admin', 'harvard', 'ai', 'arabboy'));
ALTER TABLE articles DROP CONSTRAINT articles_source_chk,
    ADD CONSTRAINT articles_source_chk CHECK (source IN ('test', 'admin', 'harvard', 'ai', 'arabboy'));
ALTER TABLE posts DROP CONSTRAINT posts_source_chk,
    ADD CONSTRAINT posts_source_chk CHECK (source IN ('test', 'admin', 'harvard', 'ai', 'arabboy'));

-- Activities may now be for children up to 10 (articles, videos and tips stay within 2..6).
ALTER TABLE activities DROP CONSTRAINT activities_age_range_chk,
    ADD CONSTRAINT activities_age_range_chk CHECK (min_age >= 2 AND max_age <= 10 AND min_age <= max_age);

-- The activities serve the Emotions goal ("Hissiyotlar"); it is made only where it is missing.
INSERT INTO goals (name_uz, name_ru, name_en)
SELECT 'Hissiyotlar', 'Эмоции', 'Emotions'
WHERE NOT EXISTS (
    SELECT 1 FROM goals WHERE deleted_at IS NULL
        AND (LOWER(name_en) = 'emotions' OR LOWER(name_uz) = 'hissiyotlar' OR LOWER(name_ru) = 'эмоции')
);

-- Fixed ids, so the down migration removes exactly these rows. Difficulty: Oson = easy,
-- Odatdagi and Oʻrtacha = normal, Qiyin = difficult.
INSERT INTO activities (id, min_age, max_age, duration_minutes, difficulty,
    title_uz, title_ru, title_en, main_idea_uz, main_idea_ru, main_idea_en,
    description_uz, description_ru, description_en, easier_uz, easier_ru, easier_en,
    harder_uz, harder_ru, harder_en, goal_ids, source, is_published, created_at)
SELECT v.id::uuid, v.min_age, v.max_age, v.minutes, v.difficulty,
    v.title_uz, v.title_ru, v.title_en, v.main_idea_uz, v.main_idea_ru, v.main_idea_en,
    v.description_uz, v.description_ru, v.description_en, v.easier_uz, v.easier_ru, v.easier_en,
    v.harder_uz, v.harder_ru, v.harder_en,
    ARRAY[(SELECT id FROM goals WHERE deleted_at IS NULL
        AND (LOWER(name_en) = 'emotions' OR LOWER(name_uz) = 'hissiyotlar' OR LOWER(name_ru) = 'эмоции')
        ORDER BY created_at, id LIMIT 1)],
    'arabboy', TRUE, NOW() + v.n * INTERVAL '1 millisecond'
FROM (VALUES
    -- Day 1, ages 2-3: Feeling Faces
    (1, 'a7abb000-0000-4000-8000-000000000001', 2, 3, 5, 'easy',
     'Kayfiyat yuzlari',
     'Лица настроения',
     'Feeling Faces',
     'Hissiyotlaringizni nomlasangiz, bola uni tushuna boshlaydi. Bu bola oʻz hissiyotlarini boshqarishni oʻrganishidagi ilk qadamdir.',
     'Когда вы называете свои чувства, ребёнок начинает их понимать. Это первый шаг к тому, чтобы он научился справляться со своими чувствами.',
     'When you name your own feelings, your child starts to understand them. It’s the first step toward learning to handle their own feelings.',
     '1. Har kuni bir vaqtda, bolangiz tinch turgan vaqtida, masalan, nonushtadan keyin u bilan yuzma-yuz oʻtiring.
2. Oʻzingizdan boshlang: jilmayib, “Men bugun xursandman” deng.
3. Uchta yuz ifodasini koʻrsating va ularni nomlang: xursand, xafa, jahldor. Soʻrang: “Sen-chi?”
4. Bola koʻrsatgan yuzni nomlang: “Sen xursandsan!”
5. Xafa yuzni tanlasa, quchoqlang: “Sen xafasan. Men yoningdaman.”',
     '1. Каждый день в одно и то же время, когда ребёнок спокоен, например после завтрака, сядьте напротив него.
2. Начните с себя: улыбнитесь и скажите: «Мне сегодня радостно».
3. Покажите три лица и назовите их: весёлое, грустное, сердитое. Спросите: «А у тебя какое?»
4. Назовите лицо, которое показал ребёнок: «Тебе весело!»
5. Если он выбрал грустное лицо, обнимите его: «Тебе грустно. Я рядом».',
     '1. At the same time each day, when your child is calm, for example after breakfast, sit face to face with them.
2. Start with yourself: smile and say, “I feel happy today.”
3. Show three faces and name them: happy, sad, angry. Ask: “What about you?”
4. Name the face your child shows: “You feel happy!”
5. If they pick the sad face, give them a hug: “You’re sad. I''m here.”',
     'Faqat ikki yuz ifodasini koʻrsating: xursand va xafa. Bola ularni tushuna boshlaganida yangi ifodalarni qoʻshishda davom eting.',
     'Покажите только два лица: весёлое и грустное. Когда ребёнок начнёт их понимать, постепенно добавляйте новые.',
     'Show just two faces: happy and sad. Once your child starts to understand them, keep adding new ones.',
     'Toʻrtinchi yuzni qoʻshib koʻring: qoʻrqqan. Bola yuzlarni yaxshi taniy boshlashi bilan yangi yuz ifodalarini qoʻshishda davom eting.',
     'Добавьте четвёртое лицо: испуганное. Как только ребёнок хорошо узнаёт эти лица, продолжайте добавлять новые.',
     'Add a fourth face: scared. As soon as your child recognises the faces well, keep adding new ones.'),
    -- Day 1, ages 4-6: Feelings Circle
    (2, 'a7abb000-0000-4000-8000-000000000002', 4, 6, 10, 'easy',
     'Kayfiyat davrasi',
     'Круг настроения',
     'Feelings Circle',
     'Bola nima his qilayotganini bilsak, unga toʻgʻri yordam bera olamiz.',
     'Когда мы знаем, что чувствует ребёнок, мы можем правильно его поддержать.',
     'When we know what our child is feeling, we can support them in the right way.',
     '1. Kechki ovqatdan keyin 10 daqiqaga telefon va televizorni oʻchiring. Iloji boʻlsa svetni ham oʻchirib, shinam muhit yaratish uchun sham yoki kichkina chiroq yoqib oling.
2. Oila boʻlib davra quring. Har kim aytib chiqsin: “Bugun men …, chunki, yoki lekin …”
3. Siz boshlang: “Bugun charchadim, lekin seni yaxshi ovqatlanganingni koʻrib xursand boʻldim.”
4. Bola gapirgach, uning soʻzini qaytaring: “Doʻsting oʻyinchogʻini bermadi, shuning uchun xafa boʻlding.”
5. Aytgisi kelmasa, majburlamang. Oʻz hissiyotlaringizni aytishda davom etavering.',
     '1. После ужина выключите телефон и телевизор на 10 минут. Если можно, выключите и свет, зажгите свечу или маленькую лампу, чтобы было уютно.
2. Сядьте всей семьёй в круг. Каждый по очереди говорит: «Сегодня мне было…, потому что… (или: но…)».
3. Начните сами: «Сегодня я устал(а), но обрадовался(ась), когда увидел(а), как хорошо ты поел(а)».
4. Когда ребёнок расскажет, повторите его слова: «Друг не дал тебе игрушку, и тебе стало обидно».
5. Если ребёнок не хочет рассказывать, не заставляйте. Просто продолжайте говорить о своих чувствах.',
     '1. After dinner, switch off phones and the TV for 10 minutes. If you can, turn off the main light too and light a candle or a small lamp to make it cosy.
2. Sit in a family circle. Everyone takes a turn: “Today I felt… because… (or: but…)”
3. Go first: “Today I was tired, but I was happy to see you eat so well.”
4. After your child speaks, repeat their words: “Your friend didn''t share the toy, so you felt upset.”
5. If they don''t want to talk, don''t push. Just keep sharing your own feelings.',
     'Ob-havo orqali soʻrang: “Ichingda bugun quyoshmi, bulutmi yoki yomgʻir?”',
     'Спросите через погоду: «Что у тебя сегодня внутри: солнышко, тучка или дождик?»',
     'Ask about the weather inside: “Is it sunny, cloudy or rainy inside you today?”',
     'Har kuni bitta yangi soʻz qoʻshing: hayajon, uyalish, gʻurur.',
     'Каждый день добавляйте одно новое слово: волнение, стыд, гордость.',
     'Add one new word each day: excited, embarrassed, proud.'),
    -- Day 1, ages 7-10: End-of-Day Circle
    (3, 'a7abb000-0000-4000-8000-000000000003', 7, 10, 15, 'normal',
     'Kun yakuni davrasi',
     'Круг в конце дня',
     'End-of-Day Circle',
     'Hissiyotini aniq ayta oladigan bola uni boshqarishni ham osonroq oʻrganadi.',
     'Ребёнку, который может точно назвать своё чувство, легче научиться с ним справляться.',
     'A child who can name a feeling clearly finds it easier to learn how to handle it.',
     '1. Haftada kamida uch marta kechqurun oila boʻlib davra quring.
2. Shinamlik yaratish uchun svetni oʻchirib, sham yoki kichik chiroq yoqib qoʻying.
3. Hamma kayfiyatini barmoqlarida 1 dan 5 gacha koʻrsatadi: “Xursandligim 5 barmoq (juda xursand), xafaligim 1 barmoq (yaʼni kam).”
4. Navbat bilan hamma aytib chiqadi: bugun qaysi his eng kuchli boʻldi va nega.
5. Qolganlar faqat tinglaydi, maslahat bermaydi. Oxirida “Aytganing uchun rahmat” deydi.
6. Boladan soʻrang: “Bu mashgʻulot seni nima his qilishga undadi?”',
     '1. Хотя бы три вечера в неделю собирайтесь всей семьёй в круг.
2. Для уюта выключите свет и зажгите свечу или небольшую лампу.
3. Каждый показывает силу своего чувства на пальцах от 1 до 5: «Радость у меня на 5 пальцев (очень радостно), грусть на 1 палец (то есть совсем немного)».
4. По очереди каждый рассказывает, какое чувство сегодня было самым сильным и почему.
5. Остальные только слушают и не дают советов. В конце говорят: «Спасибо, что рассказал(а)».
6. Спросите ребёнка: «Что ты почувствовал(а) во время этого занятия?»',
     '1. At least three evenings a week, sit together as a family in a circle.
2. To make it cosy, turn off the main light and light a candle or a small lamp.
3. Everyone shows how strong a feeling is on their fingers, from 1 to 5: “My happiness is 5 fingers (very happy), my sadness is 1 finger (just a little).”
4. Take turns: which feeling was strongest today, and why?
5. Everyone else just listens and gives no advice. At the end they say, “Thanks for telling us.”
6. Ask your child: “How did this circle make you feel?”',
     'Oʻzingiz turli hissiyotlarni nomlang va bola bu hissiyotlarni qanchalik his qilganini barmoqlari bilan koʻrsatsin. Masalan, jahli chiqish, 3 ta barmoq, “chunki ukam oʻyinchogʻimni olib qoʻydi”.',
     'Сами называйте разные чувства, а ребёнок показывает на пальцах, насколько сильно он их сегодня чувствовал. Например: злость, 3 пальца, «потому что брат забрал мою игрушку».',
     'You name different feelings and your child shows on their fingers how strongly they felt each one today. For example: angry, 3 fingers, “because my brother took my toy.”',
     'Bola bir hafta kundalik yuritsin. Hafta davomida qanday hislar his qilganini va bu qaysi vaziyatlarda boʻlganini yozib borsin. Har oila davrasida kundaligidan ochib oʻqib berishi mumkin.',
     'Пусть ребёнок неделю ведёт дневник: какие чувства он испытывал и в каких ситуациях. На каждом семейном круге он может открыть дневник и прочитать запись.',
     'Your child keeps a diary for a week: what feelings they had and in which situations. At each family circle they can open it and read an entry aloud.'),
    -- Day 2, ages 2-3: Read My Face
    (4, 'a7abb000-0000-4000-8000-000000000004', 2, 3, 5, 'easy',
     'Yuzimdan oʻqi',
     'Прочитай по лицу',
     'Read My Face',
     'Kichkintoylarimiz hissiyotlarni avval yuzdan oʻqishni oʻrganadi.',
     'Наши малыши сначала учатся узнавать чувства по лицу.',
     'Our little ones first learn to read feelings from faces.',
     '1. Bolangiz bilan yuzma-yuz oʻtiring.
2. Xursand yuz qiling va ayting: “Men xursandman!”
3. Soʻrang: “Sen ham qila olasanmi?” Takrorlasa, maqtang. Qila olmasa, majburlamang, oʻrganishi uchun bir qancha vaqt kerak boʻlishi mumkin.
4. Keyin xafa va hayron yuzni ham shunday koʻrsating.
5. Oxirida oʻyinchoqni oling: “Ayiqcha xafa. Uni xursand qilamizmi?”',
     '1. Сядьте напротив ребёнка.
2. Сделайте весёлое лицо и скажите: «Мне весело!»
3. Спросите: «А ты так сможешь?» Если повторит, похвалите. Если не получается, не заставляйте: чтобы научиться, может понадобиться время.
4. Потом так же покажите грустное и удивлённое лицо.
5. В конце возьмите игрушку: «Мишка грустит. Давай его развеселим?»',
     '1. Sit face to face with your child.
2. Make a happy face and say: “I''m happy!”
3. Ask: “Can you do it too?” If they copy you, praise them. If they can’t yet, don''t push: learning may take a while.
4. Then show a sad face and a surprised face in the same way.
5. Finish with a toy: “Teddy is sad. Shall we cheer him up?”',
     'Bitta yuzni koʻzgu oldida birga qilib koʻring.',
     'Сделайте одно лицо вместе перед зеркалом.',
     'Make one face together in front of a mirror.',
     'Bola yuz ifodasini koʻrsatishini soʻrang, siz esa topib koʻring. Bir marta ataylab xato qiling.',
     'Попросите ребёнка показать лицо, а вы угадывайте. Один раз нарочно ошибитесь.',
     'Ask your child to make a face while you guess. Get it wrong once on purpose.'),
    -- Day 2, ages 4-6: Feelings Charades
    (5, 'a7abb000-0000-4000-8000-000000000005', 4, 6, 10, 'normal',
     'Hissiyotlar pantomimasi',
     'Пантомима чувств',
     'Feelings Charades',
     'Boshqalarning hissiyotini yuzidan tanish hamdardlik qilishni oʻrganishning boshlanishi hisoblanadi.',
     'Узнавать чувства других по лицу значит делать первый шаг к сочувствию.',
     'Recognising other people’s feelings from their faces is where empathy begins.',
     '1. Oltita qogʻozga yuz chizing: xursand, xafa, jahldor, hayron, qoʻrqqan, xavotirli. Yoki doʻkonlardan tayyor kartalarni sotib olishingiz mumkin.
2. Kartani oling va hissiyotni soʻzsiz koʻrsating. Kichkintoyingiz yoki oila aʼzolaringiz topib koʻrsin.
3. Siz boshlang, masalan, qoʻrquv: koʻzlar katta, qoʻllar koʻkrakda.
4. Kim topsa, keyingi kartani oʻsha oladi.
5. Soʻrang: “Qanday bilding? Nimani koʻrding?”',
     '1. Нарисуйте лица на шести листочках: весёлое, грустное, сердитое, удивлённое, испуганное, встревоженное. Можно купить готовые карточки в магазине.
2. Возьмите карточку и покажите чувство без слов. Ребёнок или другие члены семьи угадывают.
3. Начните сами, например страх: глаза большие, руки прижаты к груди.
4. Кто угадал, тот берёт следующую карточку.
5. Спросите: «Как ты догадался(ась)? Что ты увидел(а)?»',
     '1. Draw faces on six pieces of paper: happy, sad, angry, surprised, scared, worried. Or buy ready-made cards in a shop.
2. Pick a card and act out the feeling without words. Your child or other family members guess.
3. Go first, for example scared: big eyes, hands on your chest.
4. Whoever guesses takes the next card.
5. Ask: “How did you know? What did you see?”',
     'Musiqa qoʻying. Toʻxtaganda hamma kartada koʻrsatilgan yuz ifodasini qilib qotib turishi kerak.',
     'Включите музыку. Когда она остановится, все замирают с лицом, как на карточке.',
     'Play some music. When it stops, everyone freezes with the face on the card.',
     'Vaziyat ayting: “Muzqaymoq yerga tushib ketdi.” Qolganlar hissiyotni topadi.',
     'Назовите ситуацию: «Мороженое упало на землю». Остальные угадывают чувство.',
     'Describe a situation: “The ice cream fell on the ground.” The others guess the feeling.'),
    -- Day 2, ages 7-10: Tricky Feelings
    (6, 'a7abb000-0000-4000-8000-000000000006', 7, 10, 15, 'normal',
     'Murakkab tuygʻular',
     'Сложные чувства',
     'Tricky Feelings',
     'Baʼzi tuygʻular yuzda yaxshi koʻrinmaydi, shuning uchun odamning oʻzidan soʻrash muhim.',
     'Некоторые чувства плохо видны на лице, поэтому важно спрашивать самого человека.',
     'Some feelings don''t show clearly on the face, so it’s important to ask the person.',
     '1. Kichik qogʻoz boʻlaklariga yozing: gʻurur, uyalish, hasad, umidsizlik, aybdorlik, zerikish, minnatdorlik.
2. Navbat bilan qogʻoz boʻlaklarini olib, tuygʻuni soʻzsiz koʻrsating. Farzandingiz yoki boshqa oila aʼzolaringiz topib koʻrishi kerak.
3. Har gal soʻrang: “Nima topishingga yordam berdi? Kimdir boshqacha tushundimi?”
4. Bitta tuygʻuni ikki xil darajada koʻrsatib koʻring: “jahli chiqqan” va “gʻazabdan qaynagan”.
5. Gaplashing: “Birovning tuygʻusini notoʻgʻri tushunsak, nima boʻladi?”',
     '1. Напишите на маленьких листочках: гордость, стыд, зависть, разочарование, вина, скука, благодарность.
2. По очереди тяните листочки и показывайте чувство без слов. Ребёнок или другие члены семьи угадывают.
3. Каждый раз спрашивайте: «Что помогло угадать? Кто-то понял по-другому?»
4. Покажите одно чувство с разной силой: «рассердился» и «кипит от злости».
5. Поговорите: «Что бывает, если мы неправильно понимаем чувства другого?»',
     '1. Write on small slips of paper: proud, embarrassed, jealous, disappointed, guilty, bored, grateful.
2. Take turns drawing a slip and acting out the feeling without words. Your child or other family members guess.
3. Each time, ask: “What helped you guess? Did anyone read it differently?”
4. Act out one feeling at two strengths: “annoyed” and “boiling with anger.”
5. Talk about it: “What happens when we misread someone’s feelings?”',
     'Hissiyotlar sonini kamaytiring va bir necha marta qayta oʻynab koʻring va bola yaxshi tushuna boshlashi bilan qiyinlashtirib ketavering.',
     'Возьмите меньше чувств и сыграйте несколько раз. Когда ребёнок начнёт хорошо понимать, постепенно усложняйте.',
     'Use fewer feelings and play a few rounds. Once your child gets good at it, make it harder step by step.',
     'Vaziyat berib koʻring, masalan, doʻsti bilan urishib qolgan. Qolganlar unga qanday yordam berishni aytadi.',
     'Дайте ситуацию, например: поссорился с другом. Остальные говорят, как ему можно помочь.',
     'Give a situation, for example: fell out with a friend. The others say how they could help.'),
    -- Day 3, ages 2-3: My Heart Goes Thump
    (7, 'a7abb000-0000-4000-8000-000000000007', 2, 3, 5, 'easy',
     'Yuragim duk-duk qilyapti',
     'Сердечко тук-тук',
     'My Heart Goes Thump',
     'Hissiyotlar tanada ham seziladi, buni kichkintoy ham payqay oladi.',
     'Чувства ощущаются и в теле, и даже малыш может это заметить.',
     'Feelings show up in the body too, and even a toddler can notice it.',
     '1. Birga 10 marta sakrang.
2. Bolaning qoʻlini koʻkragiga qoʻying yoki qulogʻini sizning koʻkragingizga qoʻysin: “Eshit, yuraging duk-duk qilyapti!”
3. Birga sekin nafas oling va bir ozdan keyin qayta eshitib koʻring: “Endi yurak sekinlashdi va tinchlandi.”
4. Ayting: “Qoʻrqqanda ham yurak tez uradi.”
5. Quchoqlab yakunlang.',
     '1. Вместе попрыгайте 10 раз.
2. Положите ладошку ребёнка ему на грудь или пусть он приложит ухо к вашей груди: «Слышишь, сердечко стучит тук-тук!»
3. Вместе медленно подышите и через минутку послушайте снова: «Теперь сердечко замедлилось и успокоилось».
4. Скажите: «Когда страшно, сердечко тоже стучит быстро».
5. Закончите объятием.',
     '1. Jump 10 times together.
2. Put your child''s hand on their chest, or let them put their ear to your chest: “Listen, your heart goes thump-thump!”
3. Breathe slowly together, then listen again after a little while: “Now your heart has slowed down and calmed.”
4. Say: “When we’re scared, our heart beats fast too.”
5. Finish with a hug.',
     'Faqat sakrang va yurakni tinglang.',
     'Просто попрыгайте и послушайте сердечко.',
     'Just jump and listen to the heart.',
     'Oʻyinchoqni olib soʻrang: “Ayiqcha qoʻrqdi. Qayeri qoʻrqyapti?”',
     'Возьмите игрушку и спросите: «Мишка испугался. Где у него страшно?»',
     'Pick up a toy and ask: “Teddy got scared. Where does he feel it?”'),
    -- Day 3, ages 4-6: Our Bodies' Clues
    (8, 'a7abb000-0000-4000-8000-000000000008', 4, 6, 10, 'normal',
     'Tanamiz belgilari',
     'Подсказки тела',
     'Our Bodies'' Clues',
     'Tana qanday javob berishini bilgan bola hissiyotni u kuchayib ketmasidan oldin payqaydi.',
     'Ребёнок, который знает, как реагирует его тело, замечает чувство раньше, чем оно станет слишком сильным.',
     'A child who knows how their body reacts can catch a feeling before it gets too strong.',
     '1. Katta qogʻozga odamcha chizing.
2. Soʻrang: “Jahling chiqqanda tanangda nima boʻladi?” Kerak boʻlsa, yordam bering: yuz qiziydi, musht tugiladi.
3. Bola bu joylarni qizilga boʻyasin.
4. Qoʻrquv aks etadigan joylarni koʻkka, xursandlikni esa sariqqa boʻyang.
5. Rasmni osib qoʻying. Keyinroq soʻrang: “Mushting tugilsa, bu nimani bildiradi?”',
     '1. Нарисуйте на большом листе человечка.
2. Спросите: «Что происходит с твоим телом, когда ты злишься?» Если нужно, подскажите: горит лицо, сжимаются кулаки.
3. Пусть ребёнок закрасит эти места красным.
4. Места, где чувствуется страх, закрасьте синим, а радость жёлтым.
5. Повесьте рисунок. Позже спросите: «Если кулаки сжимаются, что это значит?»',
     '1. Draw a simple person on a big sheet of paper.
2. Ask: “What happens in your body when you’re angry?” Help if needed: a hot face, tight fists.
3. Your child colours those places red.
4. Colour the places where fear shows blue, and happiness yellow.
5. Hang it up. Later, ask: “If your fists get tight, what does that mean?”',
     'Rasmsiz oʻynang: hissiyotni ayting, bola uni tanasining qayerida sezishini koʻrsatsin.',
     'Играйте без рисунка: назовите чувство, а ребёнок покажет, где оно в теле.',
     'Play without the drawing: name a feeling and your child points to where they feel it.',
     '“Tana detektivi”: siz belgilarni aytasiz, bola hissiyotni topadi. Masalan, yuzi bir oz qizargani, lablari keng yoyilib, tabassum boʻlganda bola qanday hissiyotni his qilayotganini topishi kerak.',
     '«Детектив тела»: вы описываете подсказки, а ребёнок угадывает чувство. Например: щёки немного порозовели, губы растянулись в широкой улыбке. Что чувствует человек?',
     '“Body Detective”: you describe the clues and your child guesses the feeling. For example: cheeks a little pink, lips stretched into a wide smile. What is the person feeling?'),
    -- Day 3, ages 7-10: Warning Signs
    (9, 'a7abb000-0000-4000-8000-000000000009', 7, 10, 15, 'normal',
     'Ogohlantiruvchi belgilar',
     'Сигналы тела',
     'Warning Signs',
     'Oʻz hissiyotlari belgilarini bilgan bola jahl yoki xavotir kuchaymasdan oldin toʻxtab, oʻzini tinchlantira oladi.',
     'Ребёнок, который знает сигналы своих чувств, может остановиться и успокоить себя, пока злость или тревога не стали сильными.',
     'A child who knows the signs of their own feelings can stop and calm themselves before anger or worry gets strong.',
     '1. Bola oʻz tanasining xaritasini chizsin. U yerda tanasining shakli va asosiy organlari boʻlishi kerak, masalan, yurak, miya, oshqozon.
2. Uch hissiyotni tanlang: jahl, xavotir, xursandlik. Har birining rangini kelishib oling, masalan, jahl qizil.
3. Soʻrang: “Bu his boshlanganda tanangda birinchi nima oʻzgaradi?” Bola buni tana xaritasiga yozsin.
4. Siz ham xaritangizni chizing va solishtiring: “Men xavotir olsam, yuragim ogʻriydi. Sen-chi?”
5. Birga reja tuzing: “Mushtim tugilsa, uch marta chuqur nafas olaman.” Bir hafta sinab koʻring.',
     '1. Пусть ребёнок нарисует карту своего тела: контур тела и главные органы, например сердце, мозг, желудок.
2. Выберите три чувства: злость, тревога, радость. Договоритесь о цвете для каждого, например злость красная.
3. Спросите: «Что первым меняется в теле, когда это чувство начинается?» Пусть ребёнок запишет это на карте тела.
4. Нарисуйте и свою карту и сравните: «Когда я волнуюсь, у меня болит сердце. А у тебя?»
5. Вместе составьте план: «Если сжимаются кулаки, я сделаю три глубоких вдоха». Попробуйте его неделю.',
     '1. Your child draws a map of their body: the outline and the main organs, such as the heart, brain and stomach.
2. Pick three feelings: anger, worry, happiness. Agree on a colour for each, for example anger is red.
3. Ask: “What changes first in your body when this feeling starts?” Your child writes it on the body map.
4. Draw your own map and compare: “When I''m worried, my heart aches. What about you?”
5. Make a plan together: “If my fists get tight, I’ll take three deep breaths.” Try it for a week.',
     'Faqat jahl bilan boshlang va jahl chiqqan vaziyatlarni chuqur nafas olib oʻzini tinchlantirish haqida reja tuzing.',
     'Начните только со злости и составьте план, как успокаиваться глубоким дыханием, когда злость приходит.',
     'Start with anger only, and make a plan for calming down with deep breaths when anger comes.',
     'Bir hafta har kuni kechqurun yozib borsin: “Bugun turli vaziyatlarda tanam qanday belgi berdi?”. Hafta oxirida uni tahlil qiling va oʻzini tinchlantirish uchun maslahatlar bering.',
     'Пусть неделю каждый вечер записывает: «Какие сигналы сегодня давало моё тело в разных ситуациях?» В конце недели разберите записи вместе и дайте советы, как себя успокаивать.',
     'Each evening for a week, your child writes down: “What signs did my body give me today, in different situations?” At the end of the week, go through it together and share tips for calming down.'),
    -- Day 4, ages 2-3: Feelings in Pictures
    (10, 'a7abb000-0000-4000-8000-000000000010', 2, 3, 5, 'easy',
     'Rasmdagi hissiyotlar',
     'Чувства на картинках',
     'Feelings in Pictures',
     'Kitobdagi yuzlarga qarab, bola hissiyotlarni tanishni oʻrganadi.',
     'Рассматривая лица в книжке, ребёнок учится узнавать чувства.',
     'Looking at faces in books teaches a child to recognise feelings.',
     '1. Rasmli kitob yoki oilaviy albomni oling.
2. Bolani tizzangizga oʻtqazing va sekin varaqlang.
3. Turli odamlar yoki qahramonlarni koʻrsating: “Qara, quyoncha. U xursandmi yoki xafa?”
4. Javob boʻlmasa, oʻzingiz ayting: “U xafa. Sabzisi yoʻqolibdi.”
5. Soʻrang: “Unga qanday yordam beramiz?” Rasmni birga silang.',
     '1. Возьмите книжку с картинками или семейный альбом.
2. Посадите ребёнка на колени и медленно листайте.
3. Показывайте разных людей или героев: «Смотри, зайчик. Он весёлый или грустный?»
4. Если ответа нет, скажите сами: «Ему грустно. Он потерял морковку».
5. Спросите: «Как ему помочь?» Вместе погладьте картинку.',
     '1. Take a picture book or a family photo album.
2. Sit your child on your lap and turn the pages slowly.
3. Point to different people or characters: “Look, a bunny. Is he happy or sad?”
4. If there''s no answer, say it yourself: “He’s sad. He lost his carrot.”
5. Ask: “How can we help him?” Stroke the picture together.',
     'Albomdagi tanish yuzlarni koʻring: “Bu buving. Buving kulyapti!”',
     'Посмотрите знакомые лица в альбоме: «Это бабушка. Бабушка смеётся!»',
     'Look at familiar faces in the album: “That’s Grandma. She’s laughing!”',
     'Bola sahifadan xursand va xafa yuzni oʻzi topsin.',
     'Пусть ребёнок сам найдёт на странице весёлое и грустное лицо.',
     'Your child finds a happy face and a sad face on the page by themselves.'),
    -- Day 4, ages 4-6: Feelings in Fairy Tales
    (11, 'a7abb000-0000-4000-8000-000000000011', 4, 6, 10, 'normal',
     'Ertakdagi hissiyotlar',
     'Чувства в сказке',
     'Feelings in Fairy Tales',
     'Turli ertak qahramonlarining hissiyotlarini tushungan bola boshqalarga hamdard boʻlishni oʻrganadi.',
     'Ребёнок, который понимает чувства разных героев сказок, учится сочувствовать другим.',
     'A child who understands how different fairy-tale characters feel learns to feel for others.',
     '1. Bola yaxshi koʻradigan ertakni tanlang, masalan, “Zumrad va Qimmat”.
2. Oʻqish davomida 3 marta toʻxtab soʻrang: “U hozir nima his qilyapti? Nega?”
3. Qiynalsa, tanlov bering: “Xafa boʻldimi yoki xursandmi?”
4. Bolaning hayotiga bogʻlang: “Sen ham shunday boʻlganmisan?”
5. Oxirida soʻrang: “Qaysi qahramonga koʻproq achinding?”',
     '1. Выберите любимую сказку ребёнка, например «Зумрад и Киммат».
2. Во время чтения остановитесь 3 раза и спросите: «Что она сейчас чувствует? Почему?»
3. Если трудно, дайте выбор: «Ей грустно или радостно?»
4. Свяжите с жизнью ребёнка: «С тобой так бывало?»
5. В конце спросите: «Кого тебе было жальче всех?»',
     '1. Choose a story your child loves, such as “Zumrad and Qimmat.”
2. Stop 3 times while reading and ask: “How is she feeling now? Why?”
3. If it''s hard, give two choices: “Is she sad or happy?”
4. Link it to their life: “Has that ever happened to you?”
5. At the end, ask: “Who did you feel most sorry for?”',
     'Faqat rasmlarga qarab gapiring, har sahifada bitta savol bering.',
     'Рассказывайте только по картинкам, один вопрос на страницу.',
     'Tell the story from the pictures, one question per page.',
     'Bola ertakka boshqa yakun oʻylab topsin. Endi qahramon nima his qiladi va keyin nima qildi deb oʻylaysan?',
     'Пусть ребёнок придумает сказке другой конец. Что теперь чувствует герой и что, по-твоему, он сделал потом?',
     'Your child makes up a new ending. How does the character feel now, and what do you think they did next?'),
    -- Day 4, ages 7-10: Story Detective
    (12, 'a7abb000-0000-4000-8000-000000000012', 7, 10, 15, 'difficult',
     'Hikoya detektivi',
     'Детектив историй',
     'Story Detective',
     'Yozuvchi hissiyotni koʻpincha harakatlar orqali koʻrsatadi. Buni payqagan bola odamlarni ham yaxshiroq tushunishni oʻrganadi.',
     'Писатель часто показывает чувства через поступки. Ребёнок, который это замечает, учится лучше понимать и людей.',
     'Writers often show feelings through actions. A child who notices this learns to understand people better too.',
     '1. Qisqa hikoya oʻqing yoki multfilmdan parcha koʻring.
2. Bitta asar qahramonini tanlang. Boshida, oʻrtasida va oxirida u nima his qilganini birga yozing.
3. Soʻrang: “Buni qayerdan bilding? Soʻzlaridanmi yoki qilgan ishidanmi?”
4. Muhokama qiling: “Bu his uni nima qilishga undadi? Boshqacha yoʻl tanlay olarmidi?”
5. Hayotga bogʻlang: “Senda shunday boʻlganda nima qilgansan yoki qilgan boʻlar eding?”',
     '1. Прочитайте короткий рассказ или посмотрите отрывок мультфильма.
2. Выберите одного героя. Вместе запишите, что он чувствовал в начале, в середине и в конце.
3. Спросите: «Как ты это понял(а)? По словам или по поступкам?»
4. Обсудите: «Что он сделал из-за этого чувства? Мог ли поступить иначе?»
5. Свяжите с жизнью: «А что ты делал(а) или сделал(а) бы в похожей ситуации?»',
     '1. Read a short story or watch a cartoon clip together.
2. Pick one character. Write down together how they felt at the start, the middle and the end.
3. Ask: “How could you tell? From their words or their actions?”
4. Talk it over: “What did that feeling make them do? Could they have done something else?”
5. Link it to their life: “What did you do, or what would you do, in a situation like that?”',
     'Bitta qahramon va bitta vaziyatni oling. Birgalikda asar qahramonining nimalar his qilganini belgilab chiqing.',
     'Возьмите одного героя и одну ситуацию. Вместе отметьте, что чувствовал герой.',
     'Take one character and one situation. Mark together what the character felt.',
     'Bola hikoya yozsin, lekin hissiyotlarni nomlamasin. Bola uni tasvirlasin va siz uni topishga harakat qilib koʻring.',
     'Пусть ребёнок напишет историю, не называя чувств, а только описывая их. Вы попробуйте их угадать.',
     'Your child writes a story without naming any feelings, only describing them. You try to guess them.'),
    -- Day 5, ages 2-3: Big Feeling, Small Feeling
    (13, 'a7abb000-0000-4000-8000-000000000013', 2, 3, 5, 'normal',
     'Katta his, kichik his',
     'Большое и маленькое чувство',
     'Big Feeling, Small Feeling',
     'Hissiyot kichik yoki katta boʻladi, katta hisni esa kichraytirish mumkin.',
     'Чувства бывают маленькими и большими, а большое чувство можно сделать меньше.',
     'Feelings can be small or big, and a big feeling can be made smaller.',
     '1. Kichik xursandlikni koʻrsating: ozgina jilmayib, kaftlarni yaqin tuting.
2. Katta xursandlikni koʻrsating: keng jilmayib, qoʻllarni yoyib sakrang.
3. Bola ikkalasini takrorlasin.
4. Jahl bilan ham shunday qiling: kichik jahl (qovoq solish), katta jahl (oyoq tepish).
5. Birga sekin nafas olib, qoʻllarni yaqinlashtiring: “Qara, jahl kichrayib qoldi.”',
     '1. Покажите маленькую радость: лёгкая улыбка, ладошки близко друг к другу.
2. Покажите большую радость: широкая улыбка, руки в стороны, прыжок.
3. Пусть ребёнок повторит обе.
4. Так же со злостью: маленькая злость (нахмуриться), большая злость (топнуть ногой).
5. Медленно подышите вместе и сведите руки: «Смотри, злость стала маленькой».',
     '1. Show a small happy: a little smile, hands close together.
2. Show a big happy: a huge smile, arms wide, a jump.
3. Your child copies both.
4. Do the same with angry: small angry (a frown), big angry (a stamp).
5. Breathe slowly together and bring your hands in: “Look, the anger got small.”',
     'Faqat xursandlik uchun sinab koʻring: kichik va katta. Bola oʻrgangan sari boshqa hislarni ham sinab koʻring.',
     'Попробуйте только с радостью: маленькая и большая. По мере того как ребёнок учится, пробуйте и другие чувства.',
     'Try it with happy only: small and big. As your child learns, try other feelings too.',
     'Kun davomida soʻrang: “Bu kichik xafalikmi yoki katta?” Bola qoʻllari bilan koʻrsatsin. Doimiy ravishda shunday hissiyotlari hajmini baholashni oʻrgating.',
     'В течение дня спрашивайте: «Это маленькая грусть или большая?» Ребёнок показывает руками. Регулярно учите его так оценивать силу своих чувств.',
     'During the day, ask: “Is this a small sad or a big sad?” Your child shows with their hands. Keep practising this so they learn to judge how big their feelings are.'),
    -- Day 5, ages 4-6: Feelings Ladder
    (14, 'a7abb000-0000-4000-8000-000000000014', 4, 6, 10, 'normal',
     'Hissiyotlar zinasi',
     'Лесенка чувств',
     'Feelings Ladder',
     'Hissiyoti qanchalik kuchli ekanini ayta oladigan bolaga toʻgʻri yordam koʻrsatish mumkin.',
     'Ребёнку, который может сказать, насколько сильно его чувство, можно помочь правильно.',
     'When a child can say how strong a feeling is, we can give them the right help.',
     '1. Qogʻozga besh pogʻonali zina chizing: pastda “ozgina”, tepada “juda kuchli”.
2. Jahl soʻzlarini pogʻonalarga qoʻying: ranjish, sal jahli chiqish, jahli chiqish, juda jahli chiqish, gʻazablangan.
3. Tanish vaziyatni ayting, bola pogʻonani tanlasin: “Qalaming sindi. Qaysi pogʻona boʻladi?”
4. Xursandlik bilan ham shunday qiling: mamnun, biroz xursand, xursand, juda xursand.
5. Zina rasmini devorga yopishtirib qoʻying va vaqti-vaqti bilan soʻrang: “Hozir qaysi pogʻonadasan?”',
     '1. Нарисуйте на бумаге лесенку из пяти ступенек: внизу «чуть-чуть», наверху «очень сильно».
2. Расставьте по ступенькам слова про злость: обида, немного сердится, сердится, очень сердится, в ярости.
3. Назовите знакомую ситуацию, а ребёнок выберет ступеньку: «Сломался карандаш. Какая это ступенька?»
4. Так же с радостью: доволен, немного рад, рад, очень рад.
5. Приклейте лесенку на стену и время от времени спрашивайте: «На какой ты сейчас ступеньке?»',
     '1. Draw a five-step ladder on paper: “a little” at the bottom, “very strong” at the top.
2. Put anger words on the steps: hurt, a bit cross, cross, very cross, furious.
3. Name a familiar situation and your child picks a step: “Your pencil broke. Which step is that?”
4. Do the same for happy: pleased, a bit happy, happy, very happy.
5. Stick the ladder on the wall and ask now and then: “Which step are you on right now?”',
     'Uch pogʻona: ozgina, oʻrtacha, kuchli.',
     'Три ступеньки: чуть-чуть, средне, сильно.',
     'Three steps: a little, medium, a lot.',
     'Soʻrang: “Bir pogʻona pastga tushish uchun nima yordam beradi?” va oʻzingiz unga bir necha gʻoyalar berib koʻring. Masalan, jahlini tushirish uchun chuqur nafas olish yoki onasini quchoqlash.',
     'Спросите: «Что поможет спуститься на одну ступеньку?» и сами предложите несколько идей. Например, чтобы злость уменьшилась, сделать глубокий вдох или обнять маму.',
     'Ask: “What would help you go down one step?” and offer a few ideas yourself. For example, to make anger smaller, take a deep breath or hug Mum.'),
    -- Day 5, ages 7-10: Feelings Map
    (15, 'a7abb000-0000-4000-8000-000000000015', 7, 10, 15, 'difficult',
     'Hissiyotlar xaritasi',
     'Карта чувств',
     'Feelings Map',
     'Hissiyotini aniq belgilay olgan bola oʻziga nima kerakligini ham tushunadi: tinchlanishmi yoki dam olish.',
     'Ребёнок, который точно определяет своё чувство, понимает и то, что ему нужно: успокоиться или отдохнуть.',
     'A child who can pin down a feeling also understands what they need: to calm down or to rest.',
     '1. Qogʻozni ikki kesishuvchi chiziqlar bilan toʻrtga boʻling. Tik chiziq: pastda “sust”, tepada “kuchli”. Yotiq chiziq: chapda “yoqimsiz”, oʻngda “yoqimli”.
2. Boʻlaklarni boʻyang: qizil (kuchli, yoqimsiz), sariq (kuchli, yoqimli), koʻk (sust, yoqimsiz), yashil (sust, yoqimli).
3. Birga soʻzlarni joylashtiring: gʻazab, hayajon, zerikish, xotirjamlik, xavotir, charchoq.
4. Har kim bugungi kayfiyatini belgilasin va sababini aytsin.
5. Soʻrang: “Qizil qismda senga nima yordam beradi? Koʻk qismda-chi?”',
     '1. Разделите лист двумя пересекающимися линиями на четыре части. Вертикальная линия: внизу «слабое», вверху «сильное». Горизонтальная: слева «неприятное», справа «приятное».
2. Раскрасьте части: красная (сильное, неприятное), жёлтая (сильное, приятное), синяя (слабое, неприятное), зелёная (слабое, приятное).
3. Вместе расставьте слова: ярость, восторг, скука, спокойствие, тревога, усталость.
4. Каждый отмечает своё настроение сегодня и говорит почему.
5. Спросите: «Что тебе помогает в красной части? А в синей?»',
     '1. Divide a sheet into four with two crossing lines. Up and down: “weak” at the bottom, “strong” at the top. Left to right: “unpleasant” to “pleasant.”
2. Colour the parts: red (strong, unpleasant), yellow (strong, pleasant), blue (weak, unpleasant), green (weak, pleasant).
3. Place words together: furious, excited, bored, calm, worried, tired.
4. Everyone marks today''s mood and says why.
5. Ask: “What helps you when you’re in the red part? And the blue?”',
     '1 dan 10 gacha bitta chiziq chizing: his qanchalik kuchli ekanligini ushbu chiziqda kiritsin?',
     'Нарисуйте одну линию от 1 до 10: пусть ребёнок отметит на ней, насколько сильно его чувство.',
     'Draw one line from 1 to 10: your child marks on it how strong the feeling is.',
     'Bir hafta davomida ertalab va kechqurun belgi qoʻyib yuring, hafta oxirida birga koʻrib chiqing hamda eng koʻp belgilar qaysi hududda ekanligini tahlil qiling.',
     'Неделю отмечайтесь утром и вечером, в конце недели посмотрите вместе и разберите, в какой части больше всего отметок.',
     'Mark the map morning and evening for a week, then look at it together and see which part has the most marks.'),
    -- Day 6, ages 2-3: Dance to the Music
    (16, 'a7abb000-0000-4000-8000-000000000016', 2, 3, 5, 'easy',
     'Musiqa bilan raqs',
     'Танцуем под музыку',
     'Dance to the Music',
     'Musiqa ham hissiyot uygʻotadi. Tez va sekin kuyga harakat qilib, bola hislarni tanasida sezishni va ularni nomlashni oʻrganadi.',
     'Музыка тоже вызывает чувства. Двигаясь под быструю и медленную мелодию, ребёнок учится ощущать чувства в теле и называть их.',
     'Music stirs feelings too. Moving to fast and slow tunes, a child learns to feel emotions in the body and to name them.',
     '1. Ikki xil kuy tanlang: biri tez va quvnoq, ikkinchisi sekin va mayin, masalan, alla.
2. Tez kuyni qoʻying va birga sakrab raqs tushing: “Qara, biz xursandmiz!”
3. Keyin sekin kuyni qoʻying, sekin kuy ostida tebraning yoki bolani bagʻringizga bosib turing: “Endi tinch va xotirjammiz.”
4. Kuylarni bir necha marta almashtiring. Har gal hissiyotni nomlang.
5. Oxirida sekin kuy ostida quchoqlashib yakunlang.',
     '1. Выберите две мелодии: одну быструю и весёлую, другую медленную и нежную, например колыбельную.
2. Включите быструю мелодию и потанцуйте вместе, прыгая: «Смотри, нам весело!»
3. Потом включите медленную, тихо покачайтесь или прижмите ребёнка к себе: «Теперь нам тихо и спокойно».
4. Смените мелодии несколько раз. Каждый раз называйте чувство.
5. В конце обнимитесь под медленную мелодию.',
     '1. Pick two tunes: one fast and cheerful, one slow and gentle, such as a lullaby.
2. Play the fast tune and jump and dance together: “Look, we’re happy!”
3. Then play the slow one, sway gently or hold your child close: “Now we’re quiet and calm.”
4. Switch between the tunes a few times. Name the feeling each time.
5. Finish with a hug to the slow tune.',
     'Faqat bitta quvnoq kuy bilan raqs tushing va “xursand” soʻzini takrorlang. Bola oʻrgangan sari sekin kuyni ham qoʻshing.',
     'Потанцуйте только под одну весёлую мелодию и повторяйте слово «весело». Когда ребёнок освоится, добавьте медленную.',
     'Dance to one cheerful tune only and keep saying “happy.” As your child gets it, add the slow tune.',
     'Kuy toʻxtaganda bola musiqaga mos yuz ifodasini koʻrsatsin: xursand yoki tinch. Asta-sekin gʻamgin kuyni ham qoʻshib koʻring.',
     'Когда музыка останавливается, ребёнок показывает подходящее лицо: весёлое или спокойное. Постепенно добавьте и грустную мелодию.',
     'When the music stops, your child makes a matching face: happy or calm. Little by little, add a sad tune too.'),
    -- Day 6, ages 4-6: The Colour of a Tune
    (17, 'a7abb000-0000-4000-8000-000000000017', 4, 6, 10, 'easy',
     'Kuyning rangi',
     'Цвет мелодии',
     'The Colour of a Tune',
     'Musiqadagi kayfiyatni rang bilan ifodalagan bola hislarni soʻzsiz ham bildirish mumkinligini tushunadi. Bu uning hissiyotlar lugʻatini boyitadi.',
     'Ребёнок, который выражает настроение музыки цветом, понимает, что о чувствах можно рассказать и без слов. Так растёт его словарь чувств.',
     'A child who shows a tune’s mood in colour learns that feelings can be shared without words. It grows their feelings vocabulary.',
     '1. Qogʻoz va rangli qalamlar tayyorlang. Uch xil kuy tanlang: quvnoq, gʻamgin va noodatiy, masalan, multfilmdagi qoʻrqinchli qoʻshiq.
2. Birinchi kuyni 1 daqiqa birga tinglang. Soʻrang: “Bu kuy senda qanday his uygʻotyapti?”
3. Bola shu hisni rang va chiziqlar bilan chizsin. Siz ham yonida chizing.
4. Qolgan kuylar bilan ham shunday qiling.
5. Rasmlarni solishtiring: “Nega bu yerda koʻk rangni tanlading?” Har kimning javobi har xil boʻlishi mumkin, bu normal hisoblanadi.',
     '1. Приготовьте бумагу и цветные карандаши. Выберите три мелодии: весёлую, грустную и необычную, например страшную песенку из мультфильма.
2. Минуту послушайте первую мелодию вместе. Спросите: «Какое чувство вызывает у тебя эта музыка?»
3. Пусть ребёнок нарисует это чувство цветами и линиями. Рисуйте и вы рядом.
4. Так же сделайте с остальными мелодиями.
5. Сравните рисунки: «Почему ты выбрал(а) здесь синий?» У каждого ответ может быть свой, и это нормально.',
     '1. Get paper and coloured pencils. Pick three tunes: cheerful, sad and unusual, such as a scary song from a cartoon.
2. Listen to the first tune together for a minute. Ask: “What feeling does this music give you?”
3. Your child draws that feeling with colours and lines. Draw alongside them.
4. Do the same with the other tunes.
5. Compare the drawings: “Why did you choose blue here?” Everyone’s answer can be different, and that’s fine.',
     'Faqat ikki turdagi qoʻshiq tanlang: quvnoq va gʻamgin. Bola chizmasdan, mos rangni barmogʻi bilan koʻrsatsa ham boʻladi.',
     'Выберите только две песни: весёлую и грустную. Можно не рисовать, а просто показать пальцем подходящий цвет.',
     'Choose just two songs: a cheerful one and a sad one. Instead of drawing, your child can point to a matching colour.',
     'Bola kuyni tinglab, qahramon va qisqa voqea oʻylab topsin: “Shu kuy chalinganda qahramon nima his qilyapti va nima bilan shugʻullanyapti?”',
     'Пусть ребёнок, слушая мелодию, придумает героя и короткую историю: «Что чувствует герой, когда звучит эта музыка, и чем он занят?»',
     'While listening, your child invents a character and a short story: “How does the character feel when this music plays, and what are they doing?”'),
    -- Day 6, ages 7-10: Feelings Playlist
    (18, 'a7abb000-0000-4000-8000-000000000018', 7, 10, 15, 'normal',
     'Hissiyotlar musiqa roʻyxati',
     'Плейлист чувств',
     'Feelings Playlist',
     'Musiqa kayfiyatga taʼsir qiladi. Buni bilgan bola kerak paytda musiqa yordamida oʻzini tinchlantira yoki ruhlantira oladi.',
     'Музыка влияет на настроение. Ребёнок, который это знает, может в нужный момент успокоить или подбодрить себя музыкой.',
     'Music affects mood. A child who knows this can use music to calm down or cheer up when they need it.',
     '1. Birga 4–5 ta qoʻshiq yoki kuy tinglang: bir qismini bola, bir qismini siz tanlang.
2. Har biridan keyin soʻrang: “Bu kuy senda qanday hissiyotlarni uygʻotdi? Qanchalik kuchli, 1 dan 5 gacha?”
3. Javoblarni jadvalga yozing: qoʻshiq, qaysi hissiyotga tegishli ekanligi, kuchi.
4. Muhokama qiling: “Qaysi kuy jahling chiqqanda tinchlantiradi? Qaysi biri charchaganingda kuch beradi?”
5. Birga ikkita roʻyxat tuzing: “Tinchlanish uchun” va “Kayfiyatni koʻtarish uchun”. Roʻyxatni telefonda yoki qogʻozda saqlang.',
     '1. Послушайте вместе 4–5 песен или мелодий: часть выбирает ребёнок, часть вы.
2. После каждой спросите: «Какие чувства вызвала у тебя эта песня? Насколько сильные, от 1 до 5?»
3. Записывайте ответы в таблицу: песня, к какому чувству она относится, сила.
4. Обсудите: «Какая мелодия успокаивает, когда ты злишься? Какая даёт силы, когда устал(а)?»
5. Составьте вместе два списка: «Чтобы успокоиться» и «Чтобы поднять настроение». Сохраните их в телефоне или на бумаге.',
     '1. Listen to 4–5 songs or tunes together: your child picks some, you pick some.
2. After each one, ask: “What feelings did this song bring up for you? How strong, from 1 to 5?”
3. Write the answers in a table: song, which feeling it goes with, strength.
4. Talk it over: “Which tune calms you when you’re angry? Which one gives you energy when you’re tired?”
5. Make two lists together: “To calm down” and “To cheer up.” Keep them on a phone or on paper.',
     'Ikki kuy bilan boshlang va faqat hisni nomlang. Bola yaxshi tushuna boshlashi bilan hisning kuchini baholashni ham qoʻshing.',
     'Начните с двух мелодий и просто называйте чувство. Когда ребёнок начнёт хорошо понимать, добавьте оценку силы.',
     'Start with two tunes and just name the feeling. Once your child gets it, add the 1-to-5 strength.',
     'Bir hafta davomida bola qiynalgan paytda roʻyxatdagi qoʻshiqlardan foydalansin va kechqurun yozsin: “Kuy yordam berdimi? Qanday?” Hafta oxirida birga koʻrib chiqing.',
     'Неделю ребёнок в трудный момент включает песни из списка, а вечером записывает: «Помогла ли музыка? Как?» В конце недели посмотрите записи вместе.',
     'For a week, when your child is having a hard time, they use songs from the list and write each evening: “Did the music help? How?” Look at it together at the end of the week.'),
    -- Day 7, ages 2-3: Teddy’s Day
    (19, 'a7abb000-0000-4000-8000-000000000019', 2, 3, 5, 'easy',
     'Ayiqchaning kuni',
     'День мишки',
     'Teddy’s Day',
     'Oʻyinchoq bilan kichik sahna koʻrinishi qilib, bola turli vaziyatlarda qanday hislar paydo boʻlishini xavfsiz tarzda oʻrganadi.',
     'Разыгрывая маленькие сценки с игрушкой, ребёнок в безопасной форме узнаёт, какие чувства бывают в разных ситуациях.',
     'Acting out little scenes with a toy lets a child safely learn what feelings come up in different situations.',
     '1. Bolaning sevimli oʻyinchogʻini oling, masalan, ayiqchani.
2. Qisqa sahna koʻrinishini koʻrsating: “Ayiqchaning toʻpi yoʻqolib qoldi.” Ayiqcha nomidan xafa ovozda gapiring.
3. Soʻrang: “Ayiqcha nima his qilyapti?” Javob boʻlmasa, oʻzingiz ayting: “U xafa.”
4. Birga yordam bering: toʻpni topib bering. “Endi ayiqcha xursand!”
5. Yana bir-ikki sahna koʻrsating: ayiqchaga sovgʻa berishdi, ayiqcha momaqaldiroqdan qoʻrqdi.',
     '1. Возьмите любимую игрушку ребёнка, например мишку.
2. Покажите короткую сценку: «У мишки потерялся мячик». Говорите за мишку грустным голосом.
3. Спросите: «Что чувствует мишка?» Если ответа нет, скажите сами: «Ему грустно».
4. Помогите вместе: найдите мячик. «Теперь мишка радуется!»
5. Покажите ещё одну-две сценки: мишке подарили подарок, мишка испугался грома.',
     '1. Take your child’s favourite toy, such as a teddy bear.
2. Act out a short scene: “Teddy lost his ball.” Use a sad voice for Teddy.
3. Ask: “How does Teddy feel?” If there’s no answer, say it yourself: “He’s sad.”
4. Help together: find the ball. “Now Teddy is happy!”
5. Act out one or two more scenes: Teddy gets a present, Teddy is scared of thunder.',
     'Faqat bitta sahna va bitta his bilan boshlab koʻring: xafa yoki xursand. Bola tushuna boshlagach, yangi sahnalar qoʻshib boring.',
     'Начните с одной сценки и одного чувства: грустно или радостно. Когда ребёнок начнёт понимать, постепенно добавляйте новые сценки.',
     'Start with one scene and one feeling: sad or happy. As your child starts to understand, keep adding new scenes.',
     'Bola ayiqchani oʻzi oʻynatsin, siz esa ayiqcha nima his qilayotganini topib bolaga aytib borishga harakat qiling.',
     'Пусть ребёнок сам играет за мишку, а вы попробуйте угадать, что чувствует мишка, и называйте это ребёнку вслух.',
     'Your child plays Teddy, and you try to work out how Teddy feels and say it out loud to your child.'),
    -- Day 7, ages 4-6: What If?
    (20, 'a7abb000-0000-4000-8000-000000000020', 4, 6, 10, 'normal',
     'Agar shunday boʻlsa-chi?',
     'А если бы…?',
     'What If?',
     'Oʻzini turli vaziyatlarda tasavvur qilgan bola hislarini oldindan anglashni va ularga tayyor turishni oʻrganadi.',
     'Ребёнок, который представляет себя в разных ситуациях, учится заранее понимать свои чувства и быть к ним готовым.',
     'A child who imagines themselves in different situations learns to understand their feelings ahead of time and be ready for them.',
     '1. 6–8 ta kichik qogʻozga vaziyatlarni yozing yoki chizing: “Doʻsting oʻyinchogʻini senga berdi”, “Muzqaymoq yerga tushib ketdi”, “Bogʻchaga yangi bola keldi”, “Mehmonga buving keldi”.
2. Navbat bilan qogʻoz oling va soʻrang: “Agar shunday boʻlsa, nima his qilarding?”
3. Bola javob bergach, soʻrang: “Bu his tanangning qayerida seziladi?”
4. Siz ham javob bering. Baʼzan bir xil vaziyatda ikki kishi har xil his qilishini koʻrsating.
5. Agar vaziyat xafa yoki gʻamgin boʻlsa, soʻrab koʻring: “Shunday paytda senga nima yordam beradi?”',
     '1. Напишите или нарисуйте на 6–8 листочках ситуации: «Друг дал тебе игрушку», «Мороженое упало на землю», «В садик пришёл новый ребёнок», «В гости приехала бабушка».
2. По очереди тяните листочек и спрашивайте: «Если бы так случилось, что бы ты почувствовал(а)?»
3. Когда ребёнок ответит, спросите: «Где в теле ты это чувствуешь?»
4. Отвечайте и вы. Иногда показывайте, что в одной и той же ситуации двое могут чувствовать разное.
5. Если ситуация грустная или обидная, спросите: «Что тебе помогает в такие моменты?»',
     '1. Write or draw situations on 6–8 slips of paper: “A friend gave you their toy,” “Your ice cream fell on the ground,” “A new child came to kindergarten,” “Grandma came to visit.”
2. Take turns drawing a slip and ask: “If this happened, how would you feel?”
3. After your child answers, ask: “Where in your body do you feel it?”
4. Answer too. Sometimes show that two people can feel differently in the same situation.
5. If the situation is a sad one, ask: “What helps you at moments like that?”',
     'Faqat 3 ta vaziyat va 2 ta his bilan boshlang: xursand yoki xafa. Bola oʻrgangan sari yangi hislarni qoʻshing.',
     'Начните с 3 ситуаций и 2 чувств: радостно или грустно. По мере того как ребёнок учится, добавляйте новые чувства.',
     'Start with 3 situations and 2 feelings: happy or sad. As your child learns, add new feelings.',
     'Bola oʻzi yangi vaziyat oʻylab topsin, siz yoki boshqa oila aʼzolari esa nima his qilishini aytsin.',
     'Пусть ребёнок сам придумает новую ситуацию, а вы или другие члены семьи скажете, что бы почувствовали.',
     'Your child invents a new situation and you or other family members say how you would feel.'),
    -- Day 7, ages 7-10: One Event, Many Feelings
    (21, 'a7abb000-0000-4000-8000-000000000021', 7, 10, 15, 'normal',
     'Bir voqea, har xil hislar',
     'Одно событие, разные чувства',
     'One Event, Many Feelings',
     'Bir xil voqea har xil odamlarda turli xil hislar uygʻotishi mumkin. Buni tushungan bola boshqalarning fikrini va hissiyotlarini hurmat qilishni oʻrganadi.',
     'Одно и то же событие может вызывать у разных людей разные чувства. Ребёнок, который это понимает, учится уважать мнение и чувства других.',
     'The same event can stir different feelings in different people. A child who understands this learns to respect other people’s views and feelings.',
     '1. Bitta vaziyat tanlang: “Ertaga kuchli yomgʻir yogʻadi.”
2. Birga oʻylang: bu xabarni eshitgan dehqon, sayrga chiqmoqchi boʻlgan bola va soyabon sotuvchi nima his qiladi?
3. Har bir odamning hisini va uning sababini qogʻozga yozing.
4. Yana bir vaziyat oling, masalan, “Sinfga yangi oʻquvchi keldi”: yangi oʻquvchi, uning yonida oʻtiradigan bola va oʻqituvchi nima his qiladi?
5. Gaplashing: “Kimdir sendan boshqacha his qilsa, uni qanday tushunish mumkin?”',
     '1. Выберите ситуацию: «Завтра будет сильный дождь».
2. Подумайте вместе: что почувствуют фермер, ребёнок, который собирался на прогулку, и продавец зонтов?
3. Запишите на бумаге чувство каждого и его причину.
4. Возьмите ещё одну ситуацию, например «В класс пришёл новый ученик»: что чувствуют новичок, ребёнок, который сидит рядом с ним, и учитель?
5. Поговорите: «Если кто-то чувствует не так, как ты, как его можно понять?»',
     '1. Choose a situation: “It’s going to rain hard tomorrow.”
2. Think together: how do a farmer, a child who planned a walk and an umbrella seller feel about the news?
3. Write down each person’s feeling and the reason for it.
4. Take another situation, such as “A new pupil joined the class”: how do the new pupil, the child who sits next to them and the teacher feel?
5. Talk about it: “When someone feels differently from you, how can you understand them?”',
     'Bitta vaziyat va ikki kishi bilan boshlang. Bola tushuna boshlagach, kishilar sonini oshiring.',
     'Начните с одной ситуации и двух людей. Когда ребёнок начнёт понимать, добавляйте людей.',
     'Start with one situation and two people. As your child gets it, add more people.',
     'Bola oiladagi voqeani, masalan, uyga mehmon kelishini olib, har bir oila aʼzosi nima his qilishini yozsin va sizning yozganingiz bilan solishtirsin.',
     'Пусть ребёнок возьмёт семейное событие, например приезд гостей, запишет, что чувствует каждый член семьи, и сравнит с вашими ответами.',
     'Your child takes a family event, such as guests coming to stay, writes down how each family member feels, and compares with your answers.')
) AS v (n, id, min_age, max_age, minutes, difficulty,
    title_uz, title_ru, title_en, main_idea_uz, main_idea_ru, main_idea_en,
    description_uz, description_ru, description_en, easier_uz, easier_ru, easier_en,
    harder_uz, harder_ru, harder_en);
