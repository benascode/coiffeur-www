/**
 * SCHNITT & SEELE – Internationalization (i18n) v2.1
 * Languages: de (default, Swiss German – kein ß), en, fr, it
 *
 * FIX: localStorage-Zugriff mit try/catch geschützt.
 *      iOS Safari (privater Modus) wirft SecurityError → bricht setLanguage() ab.
 *      Jetzt wird der Fehler abgefangen und die UI trotzdem aktualisiert.
 */

const i18n = (() => {
  'use strict';

  const STORAGE_KEY = 'ss_lang';
  const SUPPORTED = ['de', 'en', 'fr', 'it'];
  const DEFAULT_LANG = 'de';

  /* ── localStorage-Wrapper (sicher für iOS Safari Privat-Modus) ── */
  function storageSave(lang) {
    try { localStorage.setItem(STORAGE_KEY, lang); } catch { /* storage unavailable: keep default */ }
  }
  function storageLoad() {
    try { return localStorage.getItem(STORAGE_KEY); } catch { return null; }
  }

  // ─── Translations ──────────────────────────────────────────────────────────
  const translations = {

    // ── DEUTSCH (Schweizer Standard: kein ß) ──────────────────────────────────
    de: {
      skip_nav: 'Zum Hauptinhalt springen',
      nav_philosophy: 'Philosophie',
      nav_team: 'Team',
      nav_services: 'Leistungen',
      nav_products: 'Produkte',
      nav_contact: 'Kontakt',
      nav_cta: 'Jetzt buchen',
      lang_label: 'Sprache wählen',

      hero_eyebrow: 'Zürich · Seit 2018',
      hero_title: 'Haarkunst<br>die <em>berührt</em>',
      hero_sub: 'Ihr Refugium in der Zürcher Altstadt — Wo Präzision auf Seele trifft.',
      hero_btn_book: 'Termin buchen',
      hero_btn_services: 'Leistungen',

      philosophy_label: 'Unsere Philosophie',
      philosophy_title: 'Nicht nur ein Schnitt.<br>Eine <em>Verwandlung.</em>',
      philosophy_body: 'Grossartige Haare entstehen aus echter Verbindung. Jeder Besuch ist ein Dialog zwischen Ihrer Vision und unserem Handwerk.',
      philosophy_cta: 'Das Team kennenlernen',

      team_label: 'Die Menschen dahinter',
      team_title: 'Unser Team',
      badge_owner: 'Inhaberin',
      badge_senior: 'Senior Stylist',
      badge_stylist_f: 'Stylistin',
      badge_stylist_m: 'Stylist',
      team_mirela_role: 'Creative Director · 18 Jahre Erfahrung',
      team_luca_role: 'Colorist · Balayage Spezialist',
      team_sophie_role: 'Brautstyling · Extensions',
      team_nils_role: 'Herrenschnitt · Bartpflege',

      services_label: 'Was wir tun',
      services_title: 'Unsere Leistungen',
      service_balayage: 'Balayage',
      service_balayage_desc: 'Individuelle Freihand-Technik für natürliche Sonnenreflexe & sanfte Verläufe.',
      service_balayage_price: 'ab CHF 180',
      service_color: 'Haarfarbe',
      service_color_desc: 'Brillante Farbergebnisse, Glossing oder Ansatzfärben mit höchster Schonung.',
      service_color_price: 'ab CHF 120',
      service_cut: 'Haarschnitte',
      service_cut_desc: 'Damen, Herren & Kinder · Individuelle Beratung · Wash, Cut & Go oder Finish.',
      service_cut_price: 'ab CHF 75',
      service_styling: 'Styling',
      service_styling_desc: 'Professionelles Blow-out, Locken oder glattes Finish für jeden Anlass.',
      service_styling_price: 'ab CHF 60',
      service_extensions: 'Extensions',
      service_extensions_desc: 'Haarverdichtung oder Verlängerung mit hochwertigem Echthaar für maximales Volumen.',
      service_extensions_price: 'auf Anfrage',
      service_wedding: 'Hochzeit',
      service_wedding_desc: 'Exklusives Brautstyling inkl. Probetermin – für den schönsten Tag Ihres Lebens.',
      service_wedding_price: 'ab CHF 250',

      products_label: 'Unsere Premium Produkte',

      booking_label: 'Online Terminbuchung',
      booking_title: 'Buchen Sie Ihren<br><em>Wunschtermin</em>',
      booking_sub: 'Einfach, schnell und unverbindlich — wählen Sie Ihre Leistung, Ihr Wunschdatum und Ihren bevorzugten Stylisten.',
      form_service: 'Leistung',
      form_please_select: 'Bitte wählen…',
      form_stylist: 'Stylist/in',
      form_no_pref: 'Kein Vorzug',
      form_date: 'Wunschdatum',
      form_time: 'Uhrzeit',
      form_name: 'Vor- & Nachname',
      form_phone: 'Telefon / WhatsApp',
      form_email: 'E-Mail-Adresse',
      form_notes: 'Anmerkungen (optional)',
      ph_name: 'Ihr Name',
      ph_email: 'ihre@email.ch',
      ph_notes: 'Besondere Wünsche…',
      form_submit: 'Termin anfragen',
      form_note: 'Demo: Die Anfrage wird per E-Mail an den Betreiber dieser Demo gesendet, es wird kein Termin gebucht. Bitte nur Beispieldaten eingeben.',
      opt_ladies_cut: 'Damenschnitt',
      opt_mens_cut: 'Herrenschnitt',
      opt_kids_cut: 'Kinderschnitt',
      opt_balayage: 'Balayage / Highlights',
      opt_fullcolor: 'Vollfarbe',
      opt_keratin: 'Keratin Treatment',
      opt_bridal: 'Brautstyling',
      opt_extensions: 'Extensions',

      validation_required: 'Bitte füllen Sie alle Pflichtfelder aus: Leistung, Datum, Uhrzeit, Name und E-Mail.',
      booking_sending: 'Anfrage wird gesendet…',
      booking_success: 'Vielen Dank, {name}! Wir haben Ihre Anfrage für {service} am {date} erhalten und melden uns in Kürze.',
      booking_error: 'Es ist ein Fehler aufgetreten. Bitte versuchen Sie es erneut oder kontaktieren Sie uns telefonisch.',
      validation_email: 'Bitte geben Sie eine gültige E-Mail-Adresse ein.',
      validation_past: 'Das Datum darf nicht in der Vergangenheit liegen.',
      booking_rate: 'Zu viele Anfragen. Bitte versuchen Sie es später erneut.',
      demo_notice: 'Demo-Website: SCHNITT & SEELE ist ein fiktiver Salon. Personen, Adresse und Telefonnummer sind erfunden.',

      contact_label: 'Finden Sie uns',
      contact_title: 'Kontakt &<br>Öffnungszeiten',
      contact_address_label: 'Adresse',
      contact_contact_label: 'Kontakt',
      contact_hours_label: 'Öffnungszeiten',
      contact_route: '→ Route berechnen',
      hours_mon: 'Montag',
      hours_tue_fri: 'Dienstag – Freitag',
      hours_sat: 'Samstag',
      hours_sun: 'Sonntag',
      hours_closed: 'Geschlossen',

      footer_tagline: 'Ihr exklusiver Coiffeursalon im Herzen der Zürcher Altstadt. Wo Handwerk auf Leidenschaft und Ästhetik auf Wohlbefinden trifft.',
      footer_nav_title: 'Navigation',
      footer_contact_title: 'Kontakt',
      footer_location_title: 'Location',
      footer_directions: 'Anfahrt & Karte',
      footer_rights: 'Alle Rechte vorbehalten.',
      footer_impressum: 'Impressum',
      footer_privacy: 'Datenschutz',
    },

    // ── ENGLISH ──────────────────────────────────────────────────────────────
    en: {
      skip_nav: 'Skip to main content',
      nav_philosophy: 'Philosophy',
      nav_team: 'Team',
      nav_services: 'Services',
      nav_products: 'Products',
      nav_contact: 'Contact',
      nav_cta: 'Book now',
      lang_label: 'Select language',

      hero_eyebrow: 'Zürich · Since 2018',
      hero_title: 'Hair art<br>that <em>moves you</em>',
      hero_sub: 'Your refuge in Zürich\'s old town — where precision meets soul.',
      hero_btn_book: 'Book appointment',
      hero_btn_services: 'Services',

      philosophy_label: 'Our Philosophy',
      philosophy_title: 'Not just a cut.<br>A <em>transformation.</em>',
      philosophy_body: 'Great hair comes from genuine connection. Every visit is a dialogue between your vision and our craft.',
      philosophy_cta: 'Meet the team',

      team_label: 'The people behind it',
      team_title: 'Our Team',
      badge_owner: 'Owner',
      badge_senior: 'Senior Stylist',
      badge_stylist_f: 'Stylist',
      badge_stylist_m: 'Stylist',
      team_mirela_role: 'Creative Director · 18 years experience',
      team_luca_role: 'Colorist · Balayage Specialist',
      team_sophie_role: 'Bridal Styling · Extensions',
      team_nils_role: 'Men\'s Cut · Beard Grooming',

      services_label: 'What we do',
      services_title: 'Our Services',
      service_balayage: 'Balayage',
      service_balayage_desc: 'Freehand technique for natural sun reflections & soft gradients.',
      service_balayage_price: 'from CHF 180',
      service_color: 'Hair Color',
      service_color_desc: 'Brilliant color results, glossing or root touch-up with the utmost care.',
      service_color_price: 'from CHF 120',
      service_cut: 'Haircuts',
      service_cut_desc: 'Ladies, Men & Children · Individual consultation · Wash, Cut & Go or full finish.',
      service_cut_price: 'from CHF 75',
      service_styling: 'Styling',
      service_styling_desc: 'Professional blow-out, curls or sleek finish for any occasion.',
      service_styling_price: 'from CHF 60',
      service_extensions: 'Extensions',
      service_extensions_desc: 'Hair thickening or lengthening with premium real hair for maximum volume.',
      service_extensions_price: 'on request',
      service_wedding: 'Wedding',
      service_wedding_desc: 'Exclusive bridal styling incl. trial appointment – for the most beautiful day of your life.',
      service_wedding_price: 'from CHF 250',

      products_label: 'Our Premium Products',

      booking_label: 'Online Booking',
      booking_title: 'Book your<br><em>ideal appointment</em>',
      booking_sub: 'Simple, fast and non-binding — choose your service, preferred date and stylist.',
      form_service: 'Service',
      form_please_select: 'Please select…',
      form_stylist: 'Stylist',
      form_no_pref: 'No preference',
      form_date: 'Preferred date',
      form_time: 'Time',
      form_name: 'First & Last name',
      form_phone: 'Phone / WhatsApp',
      form_email: 'Email address',
      form_notes: 'Notes (optional)',
      ph_name: 'Your name',
      ph_email: 'your@email.com',
      ph_notes: 'Special requests…',
      form_submit: 'Request appointment',
      form_note: 'Demo: the request is e-mailed to the operator of this demo, no appointment is booked. Please enter sample data only.',
      opt_ladies_cut: 'Ladies\' cut',
      opt_mens_cut: 'Men\'s cut',
      opt_kids_cut: 'Children\'s cut',
      opt_balayage: 'Balayage / Highlights',
      opt_fullcolor: 'Full color',
      opt_keratin: 'Keratin treatment',
      opt_bridal: 'Bridal styling',
      opt_extensions: 'Extensions',

      validation_required: 'Please fill in all required fields: service, date, time, name and email.',
      booking_sending: 'Sending request…',
      booking_success: 'Thank you, {name}! We have received your request for {service} on {date} and will be in touch shortly.',
      booking_error: 'An error occurred. Please try again or contact us by phone.',
      validation_email: 'Please enter a valid email address.',
      validation_past: 'The date must not be in the past.',
      booking_rate: 'Too many requests. Please try again later.',
      demo_notice: 'Demo website: SCHNITT & SEELE is a fictional salon. People, address and phone number are made up.',

      contact_label: 'Find us',
      contact_title: 'Contact &<br>Opening Hours',
      contact_address_label: 'Address',
      contact_contact_label: 'Contact',
      contact_hours_label: 'Opening Hours',
      contact_route: '→ Get directions',
      hours_mon: 'Monday',
      hours_tue_fri: 'Tuesday – Friday',
      hours_sat: 'Saturday',
      hours_sun: 'Sunday',
      hours_closed: 'Closed',

      footer_tagline: 'Your exclusive hair salon in the heart of Zürich\'s old town. Where craftsmanship meets passion and aesthetics meet well-being.',
      footer_nav_title: 'Navigation',
      footer_contact_title: 'Contact',
      footer_location_title: 'Location',
      footer_directions: 'Directions & Map',
      footer_rights: 'All rights reserved.',
      footer_impressum: 'Legal Notice',
      footer_privacy: 'Privacy Policy',
    },

    // ── FRANÇAIS ─────────────────────────────────────────────────────────────
    fr: {
      skip_nav: 'Aller au contenu principal',
      nav_philosophy: 'Philosophie',
      nav_team: 'Équipe',
      nav_services: 'Services',
      nav_products: 'Produits',
      nav_contact: 'Contact',
      nav_cta: 'Réserver',
      lang_label: 'Choisir la langue',

      hero_eyebrow: 'Zurich · Depuis 2018',
      hero_title: 'L\'art capillaire<br>qui <em>touche</em>',
      hero_sub: 'Votre refuge dans la vieille ville de Zurich — où la précision rencontre l\'âme.',
      hero_btn_book: 'Prendre rendez-vous',
      hero_btn_services: 'Nos services',

      philosophy_label: 'Notre Philosophie',
      philosophy_title: 'Pas seulement une coupe.<br>Une <em>transformation.</em>',
      philosophy_body: 'De magnifiques cheveux naissent d\'une vraie connexion. Chaque visite est un dialogue entre votre vision et notre savoir-faire.',
      philosophy_cta: 'Rencontrer l\'équipe',

      team_label: 'Les personnes derrière',
      team_title: 'Notre Équipe',
      badge_owner: 'Propriétaire',
      badge_senior: 'Styliste senior',
      badge_stylist_f: 'Styliste',
      badge_stylist_m: 'Styliste',
      team_mirela_role: 'Directrice créative · 18 ans d\'expérience',
      team_luca_role: 'Coloriste · Spécialiste Balayage',
      team_sophie_role: 'Coiffure nuptiale · Extensions',
      team_nils_role: 'Coupe homme · Soin de barbe',

      services_label: 'Ce que nous faisons',
      services_title: 'Nos Services',
      service_balayage: 'Balayage',
      service_balayage_desc: 'Technique main levée pour des reflets naturels & des dégradés subtils.',
      service_balayage_price: 'dès CHF 180',
      service_color: 'Coloration',
      service_color_desc: 'Résultats éclatants, glossing ou retouche de racines avec le plus grand soin.',
      service_color_price: 'dès CHF 120',
      service_cut: 'Coupes',
      service_cut_desc: 'Femmes, hommes & enfants · Conseil individuel · Wash, Cut & Go ou finition.',
      service_cut_price: 'dès CHF 75',
      service_styling: 'Coiffage',
      service_styling_desc: 'Brushing professionnel, boucles ou lissage pour chaque occasion.',
      service_styling_price: 'dès CHF 60',
      service_extensions: 'Extensions',
      service_extensions_desc: 'Épaississement ou allongement avec de vrais cheveux premium pour un volume maximal.',
      service_extensions_price: 'sur demande',
      service_wedding: 'Mariage',
      service_wedding_desc: 'Coiffure nuptiale exclusive incl. essai – pour le plus beau jour de votre vie.',
      service_wedding_price: 'dès CHF 250',

      products_label: 'Nos Produits Premium',

      booking_label: 'Réservation en ligne',
      booking_title: 'Réservez votre<br><em>rendez-vous idéal</em>',
      booking_sub: 'Simple, rapide et sans engagement — choisissez votre service, votre date et votre styliste.',
      form_service: 'Service',
      form_please_select: 'Veuillez choisir…',
      form_stylist: 'Styliste',
      form_no_pref: 'Pas de préférence',
      form_date: 'Date souhaitée',
      form_time: 'Heure',
      form_name: 'Prénom & Nom',
      form_phone: 'Téléphone / WhatsApp',
      form_email: 'Adresse e-mail',
      form_notes: 'Remarques (optionnel)',
      ph_name: 'Votre nom',
      ph_email: 'votre@email.ch',
      ph_notes: 'Demandes particulières…',
      form_submit: 'Demander un rendez-vous',
      form_note: 'Démo : la demande est envoyée par e-mail à l’exploitant de cette démo, aucun rendez-vous n’est réservé. Veuillez saisir uniquement des données fictives.',
      opt_ladies_cut: 'Coupe femme',
      opt_mens_cut: 'Coupe homme',
      opt_kids_cut: 'Coupe enfant',
      opt_balayage: 'Balayage / Highlights',
      opt_fullcolor: 'Coloration complète',
      opt_keratin: 'Traitement kératine',
      opt_bridal: 'Coiffure nuptiale',
      opt_extensions: 'Extensions',

      validation_required: 'Veuillez remplir tous les champs obligatoires : service, date, heure, nom et e-mail.',
      booking_sending: 'Envoi en cours…',
      booking_success: 'Merci, {name}! Nous avons bien reçu votre demande pour {service} le {date} et nous vous contacterons bientôt.',
      booking_error: 'Une erreur est survenue. Veuillez réessayer ou nous contacter par téléphone.',
      validation_email: 'Veuillez saisir une adresse e-mail valide.',
      validation_past: 'La date ne peut pas être dans le passé.',
      booking_rate: 'Trop de demandes. Veuillez réessayer plus tard.',
      demo_notice: 'Site de démonstration : SCHNITT & SEELE est un salon fictif. Les personnes, l’adresse et le numéro de téléphone sont inventés.',

      contact_label: 'Nous trouver',
      contact_title: 'Contact &<br>Horaires d\'ouverture',
      contact_address_label: 'Adresse',
      contact_contact_label: 'Contact',
      contact_hours_label: 'Horaires d\'ouverture',
      contact_route: '→ Obtenir l\'itinéraire',
      hours_mon: 'Lundi',
      hours_tue_fri: 'Mardi – Vendredi',
      hours_sat: 'Samedi',
      hours_sun: 'Dimanche',
      hours_closed: 'Fermé',

      footer_tagline: 'Votre salon de coiffure exclusif au cœur de la vieille ville de Zurich. Où l\'artisanat rencontre la passion et l\'esthétique rencontre le bien-être.',
      footer_nav_title: 'Navigation',
      footer_contact_title: 'Contact',
      footer_location_title: 'Adresse',
      footer_directions: 'Itinéraire & Carte',
      footer_rights: 'Tous droits réservés.',
      footer_impressum: 'Mentions légales',
      footer_privacy: 'Politique de confidentialité',
    },

    // ── ITALIANO ─────────────────────────────────────────────────────────────
    it: {
      skip_nav: 'Vai al contenuto principale',
      nav_philosophy: 'Filosofia',
      nav_team: 'Team',
      nav_services: 'Servizi',
      nav_products: 'Prodotti',
      nav_contact: 'Contatto',
      nav_cta: 'Prenota ora',
      lang_label: 'Scegli la lingua',

      hero_eyebrow: 'Zurigo · Dal 2018',
      hero_title: 'Arte dei capelli<br>che <em>tocca il cuore</em>',
      hero_sub: 'Il vostro rifugio nella città vecchia di Zurigo — dove la precisione incontra l\'anima.',
      hero_btn_book: 'Prenota appuntamento',
      hero_btn_services: 'Servizi',

      philosophy_label: 'La Nostra Filosofia',
      philosophy_title: 'Non solo un taglio.<br>Una <em>trasformazione.</em>',
      philosophy_body: 'Capelli straordinari nascono da una vera connessione. Ogni visita è un dialogo tra la vostra visione e la nostra maestria.',
      philosophy_cta: 'Conosci il team',

      team_label: 'Le persone dietro',
      team_title: 'Il Nostro Team',
      badge_owner: 'Titolare',
      badge_senior: 'Stilista senior',
      badge_stylist_f: 'Stilista',
      badge_stylist_m: 'Stilista',
      team_mirela_role: 'Creative Director · 18 anni di esperienza',
      team_luca_role: 'Colorista · Specialista Balayage',
      team_sophie_role: 'Acconciature sposa · Extensions',
      team_nils_role: 'Taglio uomo · Cura barba',

      services_label: 'Cosa facciamo',
      services_title: 'I Nostri Servizi',
      service_balayage: 'Balayage',
      service_balayage_desc: 'Tecnica a mano libera per riflessi naturali & sfumature morbide.',
      service_balayage_price: 'da CHF 180',
      service_color: 'Colorazione',
      service_color_desc: 'Risultati brillanti, glossing o ricrescita con la massima cura.',
      service_color_price: 'da CHF 120',
      service_cut: 'Tagli',
      service_cut_desc: 'Donna, uomo & bambini · Consulenza individuale · Wash, Cut & Go o finish.',
      service_cut_price: 'da CHF 75',
      service_styling: 'Styling',
      service_styling_desc: 'Piega professionale, ricci o liscio perfetto per ogni occasione.',
      service_styling_price: 'da CHF 60',
      service_extensions: 'Extensions',
      service_extensions_desc: 'Infoltimento o allungamento con capelli veri premium per un volume massimo.',
      service_extensions_price: 'su richiesta',
      service_wedding: 'Matrimonio',
      service_wedding_desc: 'Acconciatura sposa esclusiva incl. prova – per il giorno più bello della vostra vita.',
      service_wedding_price: 'da CHF 250',

      products_label: 'I Nostri Prodotti Premium',

      booking_label: 'Prenotazione online',
      booking_title: 'Prenota il tuo<br><em>appuntamento ideale</em>',
      booking_sub: 'Semplice, veloce e senza impegno — scegliete il vostro servizio, la data e lo stilista preferito.',
      form_service: 'Servizio',
      form_please_select: 'Prego selezionare…',
      form_stylist: 'Stilista',
      form_no_pref: 'Nessuna preferenza',
      form_date: 'Data desiderata',
      form_time: 'Orario',
      form_name: 'Nome e Cognome',
      form_phone: 'Telefono / WhatsApp',
      form_email: 'Indirizzo e-mail',
      form_notes: 'Note (opzionale)',
      ph_name: 'Il vostro nome',
      ph_email: 'vostra@email.ch',
      ph_notes: 'Richieste particolari…',
      form_submit: 'Richiedi appuntamento',
      form_note: 'Demo: la richiesta viene inviata per e-mail al gestore di questa demo, nessun appuntamento viene prenotato. Inserite solo dati di esempio.',
      opt_ladies_cut: 'Taglio donna',
      opt_mens_cut: 'Taglio uomo',
      opt_kids_cut: 'Taglio bambini',
      opt_balayage: 'Balayage / Highlights',
      opt_fullcolor: 'Colorazione completa',
      opt_keratin: 'Trattamento cheratina',
      opt_bridal: 'Acconciatura sposa',
      opt_extensions: 'Extensions',

      validation_required: 'Prego compilare tutti i campi obbligatori: servizio, data, ora, nome ed e-mail.',
      booking_sending: 'Invio in corso…',
      booking_success: 'Grazie, {name}! Abbiamo ricevuto la vostra richiesta per {service} il {date} e vi contatteremo a breve.',
      booking_error: 'Si è verificato un errore. Riprovate o contattateci telefonicamente.',
      validation_email: 'Prego inserire un indirizzo e-mail valido.',
      validation_past: 'La data non può essere nel passato.',
      booking_rate: 'Troppe richieste. Riprovate più tardi.',
      demo_notice: 'Sito dimostrativo: SCHNITT & SEELE è un salone fittizio. Persone, indirizzo e numero di telefono sono inventati.',

      contact_label: 'Trovateci',
      contact_title: 'Contatto &<br>Orari di apertura',
      contact_address_label: 'Indirizzo',
      contact_contact_label: 'Contatto',
      contact_hours_label: 'Orari di apertura',
      contact_route: '→ Calcola itinerario',
      hours_mon: 'Lunedì',
      hours_tue_fri: 'Martedì – Venerdì',
      hours_sat: 'Sabato',
      hours_sun: 'Domenica',
      hours_closed: 'Chiuso',

      footer_tagline: 'Il vostro salone di parrucchiera esclusivo nel cuore della città vecchia di Zurigo. Dove l\'artigianato incontra la passione e l\'estetica incontra il benessere.',
      footer_nav_title: 'Navigazione',
      footer_contact_title: 'Contatto',
      footer_location_title: 'Sede',
      footer_directions: 'Percorso & Mappa',
      footer_rights: 'Tutti i diritti riservati.',
      footer_impressum: 'Note legali',
      footer_privacy: 'Informativa sulla privacy',
    },
  };

  // ─── Core Functions ────────────────────────────────────────────────────────

  function detectLanguage() {
    /* FIX: localStorage-Zugriff jetzt über sicheren Wrapper */
    const stored = storageLoad();
    if (stored && SUPPORTED.includes(stored)) return stored;

    const browser = navigator.language?.slice(0, 2).toLowerCase();
    if (SUPPORTED.includes(browser)) return browser;

    return DEFAULT_LANG;
  }

  function t(key, vars = {}, lang = currentLang) {
    const dict = translations[lang] || translations[DEFAULT_LANG];
    let text = dict[key] ?? translations[DEFAULT_LANG][key] ?? key;

    Object.entries(vars).forEach(([k, v]) => {
      text = text.replace(new RegExp(`\\{${k}\\}`, 'g'), v);
    });

    return text;
  }

  function applyTranslations(lang) {
    document.querySelectorAll('[data-i18n-placeholder]').forEach(el => {
      el.setAttribute('placeholder', t(el.getAttribute('data-i18n-placeholder'), {}, lang));
    });

    document.querySelectorAll('[data-i18n]').forEach(el => {
      const key = el.getAttribute('data-i18n');
      const value = t(key, {}, lang);

      if (/<[a-z][\s\S]*>/i.test(value)) {
        el.innerHTML = value;
      } else {
        el.textContent = value;
      }
    });
  }

  function updateHtmlLang(lang) {
    document.documentElement.setAttribute('lang', lang);
  }

  function updateSwitcherUI(lang) {
    document.querySelectorAll('.lang-btn').forEach(btn => {
      const isActive = btn.getAttribute('data-lang') === lang;
      btn.classList.toggle('active', isActive);
      btn.setAttribute('aria-pressed', String(isActive));
    });
  }

  let currentLang = DEFAULT_LANG;

  function setLanguage(lang) {
    if (!SUPPORTED.includes(lang)) {
      console.warn(`[i18n] Unsupported language: "${lang}". Falling back to "${DEFAULT_LANG}".`);
      lang = DEFAULT_LANG;
    }
    currentLang = lang;

    /* FIX: localStorage-Fehler abfangen – UI wird trotzdem aktualisiert */
    storageSave(lang);

    applyTranslations(lang);
    updateHtmlLang(lang);
    updateSwitcherUI(lang);
  }

  function getLanguage() {
    return currentLang;
  }

  function init() {
    const lang = detectLanguage();
    setLanguage(lang);

    /* FIX: Event-Delegation statt direkter Listener pro Button
       Verhindert Probleme wenn Buttons dynamisch gerendert werden */
    document.addEventListener('click', (e) => {
      const btn = e.target.closest('.lang-btn');
      if (!btn) return;
      const lang = btn.getAttribute('data-lang');
      if (lang) setLanguage(lang);
    });
  }

  return { init, setLanguage, getLanguage, t };
})();

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', i18n.init);
} else {
  i18n.init();
}
