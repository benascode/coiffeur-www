<?php
/* ============================================================
   SCHNITT & SEELE (DEMO) – BOOKING REQUEST HANDLER
   Receives the booking form (POST, multipart/form-data) and
   sends it by e-mail via authenticated SMTP (implicit TLS).
   Answers with JSON: {"ok":true} or {"ok":false,"error":"<code>"}.

   Configuration lives OUTSIDE the web root (never in git):
     <home>/private/coiffeur-contact.json
   It is written by the deploy job from the GitHub/GitLab environment
   (see README). Override the path with COIFFEUR_CONTACT_CONFIG.
   ============================================================ */

declare(strict_types=1);

// Errors go to the server log only, never into the JSON response.
ini_set('display_errors', '0');
ini_set('log_errors', '1');

const MAX_LEN = [
    'service' => 20,
    'stylist' => 20,
    'date'    => 10,
    'time'    => 5,
    'name'    => 100,
    'phone'   => 20,
    'email'   => 254,
    'notes'   => 500,
];
// Allowed values (keys, as in the <select> elements of index.html) and
// their readable names for the e-mail.
const SERVICES = [
    'damenschnitt'  => 'Damenschnitt',
    'herrenschnitt' => 'Herrenschnitt',
    'kinderschnitt' => 'Kinderschnitt',
    'balayage'      => 'Balayage / Highlights',
    'vollfarbe'     => 'Vollfarbe',
    'keratin'       => 'Keratin Treatment',
    'braut'         => 'Brautstyling',
    'extensions'    => 'Extensions',
];
const STYLISTS = [
    ''       => 'no preference',
    'mirela' => 'Mirela Voss',
    'luca'   => 'Luca Ferrini',
    'sophie' => 'Sophie Keller',
    'nils'   => 'Nils Baumann',
];
const TIMES    = ['09:00', '10:00', '11:00', '14:00', '15:00', '16:00'];
const MAX_DAYS_AHEAD = 190; // the form offers six months
const MIN_FILL_MS = 3000;
const RATE_WINDOW = 3600;

header('Content-Type: application/json; charset=utf-8');
header('Cache-Control: no-store');
header('X-Content-Type-Options: nosniff');

function respond(int $status, string $error = ''): never
{
    http_response_code($status);
    echo json_encode($error === '' ? ['ok' => true] : ['ok' => false, 'error' => $error]);
    exit;
}

function fail_server(string $reason): never
{
    error_log('contact.php: ' . $reason);
    respond(500, 'server');
}

if (($_SERVER['REQUEST_METHOD'] ?? '') !== 'POST') {
    header('Allow: POST');
    respond(405, 'method');
}

/* ── Configuration ── */
$configPath = getenv('COIFFEUR_CONTACT_CONFIG') ?: dirname(__DIR__, 2) . '/private/coiffeur-contact.json';
$config     = is_file($configPath) ? json_decode((string) file_get_contents($configPath), true) : null;
if (!is_array($config)) {
    fail_server('config file missing or not valid JSON');
}
$config += ['smtp_host' => 'asmtp.mail.hostpoint.ch', 'smtp_port' => 465];
foreach (['smtp_host', 'smtp_port', 'smtp_user', 'smtp_pass', 'from', 'to'] as $key) {
    if (empty($config[$key])) {
        fail_server("config key '$key' missing");
    }
}
foreach (['from', 'to'] as $key) {
    if (filter_var($config[$key], FILTER_VALIDATE_EMAIL) === false) {
        fail_server("config key '$key' is not an e-mail address");
    }
}

/* ── Spam protection: honeypot and fill time ── */
if (($_POST['website'] ?? '') !== '') {
    respond(200); // pretend success, drop silently
}
// Milliseconds between showing and sending the form, measured in the
// browser (independent of the visitor's clock being right).
$elapsed = filter_var($_POST['elapsed'] ?? '', FILTER_VALIDATE_INT);
if ($elapsed === false || $elapsed < MIN_FILL_MS) {
    respond(400, 'invalid');
}

/* ── Validate input ── */
$in = [];
foreach (MAX_LEN as $field => $max) {
    $value = $_POST[$field] ?? '';
    if (!is_string($value) || !mb_check_encoding($value, 'UTF-8')) {
        respond(400, 'invalid');
    }
    // Browsers send line breaks as CRLF; count them as one character like maxlength does.
    $value = trim(str_replace("\r\n", "\n", $value));
    if (mb_strlen($value) > $max) {
        respond(400, 'invalid');
    }
    // Only the notes may span several lines.
    if ($field !== 'notes' && preg_match('/[\r\n\x00]/', $value)) {
        respond(400, 'invalid');
    }
    $in[$field] = $value;
}
if ($in['name'] === '' || !array_key_exists($in['service'], SERVICES)
    || !array_key_exists($in['stylist'], STYLISTS) || !in_array($in['time'], TIMES, true)) {
    respond(400, 'invalid');
}
if ($in['phone'] !== '' && !preg_match('/^[+0-9\s()-]{7,20}$/', $in['phone'])) {
    respond(400, 'invalid');
}
// Requested day: a real calendar date from yesterday (time zones) up to
// about six months ahead.
$tz   = new DateTimeZone('Europe/Zurich');
$day  = DateTimeImmutable::createFromFormat('!Y-m-d', $in['date'], $tz);
$today = new DateTimeImmutable('today', $tz);
if ($day === false || $day->format('Y-m-d') !== $in['date']
    || $day < $today->modify('-1 day') || $day > $today->modify('+' . MAX_DAYS_AHEAD . ' days')) {
    respond(400, 'invalid');
}
if (filter_var($in['email'], FILTER_VALIDATE_EMAIL) === false) {
    respond(400, 'email');
}

/* ── Rate limit: max valid requests per IP and hour ── */
$limit   = (int) ($config['rate_limit_per_hour'] ?? 5);
$rateDir = $config['rate_dir'] ?? dirname($configPath) . '/coiffeur-contact-ratelimit';
if (!is_dir($rateDir) && !mkdir($rateDir, 0700, true) && !is_dir($rateDir)) {
    fail_server('cannot create rate limit directory');
}
$ipHash   = hash_hmac('sha256', $_SERVER['REMOTE_ADDR'] ?? '', (string) $config['smtp_pass']);
$rateFile = $rateDir . '/' . $ipHash;
$now      = time();

// Drop counters of all visitors that are older than the window. Only
// files named like a counter (64 hex chars) are ever touched.
foreach (glob($rateDir . '/*') ?: [] as $file) {
    if (preg_match('/^[0-9a-f]{64}$/', basename($file)) && is_file($file)
        && filemtime($file) < $now - RATE_WINDOW) {
        @unlink($file);
    }
}

$fh       = fopen($rateFile, 'c+');
if ($fh === false) {
    fail_server('cannot open rate limit file');
}
flock($fh, LOCK_EX);
$hits = array_filter(
    array_map('intval', explode("\n", trim((string) stream_get_contents($fh)))),
    static fn (int $t): bool => $t > $now - RATE_WINDOW
);
if (count($hits) >= $limit) {
    flock($fh, LOCK_UN);
    fclose($fh);
    respond(429, 'rate');
}
$hits[] = $now;
ftruncate($fh, 0);
rewind($fh);
fwrite($fh, implode("\n", $hits));
flock($fh, LOCK_UN);
fclose($fh);

/* ── Build the message ── */
$subject = 'Booking request (demo): ' . $in['name'] . ', ' . $in['date'] . ' ' . $in['time'];
$body    = "New booking request via the SCHNITT & SEELE demo website\n\n"
         . 'Service:  ' . SERVICES[$in['service']] . "\n"
         . 'Stylist:  ' . STYLISTS[$in['stylist']] . "\n"
         . "Date:     {$in['date']} {$in['time']}\n\n"
         . "Name:     {$in['name']}\n"
         . "E-mail:   {$in['email']}\n"
         . 'Phone:    ' . ($in['phone'] !== '' ? $in['phone'] : '-') . "\n\n"
         . "Notes:\n" . ($in['notes'] !== '' ? $in['notes'] : '-') . "\n";

$fromDomain = substr(strrchr((string) $config['from'], '@') ?: '@localhost', 1);
$headers = [
    'Date: ' . date(DATE_RFC2822),
    'Message-ID: <' . bin2hex(random_bytes(16)) . '@' . $fromDomain . '>',
    'From: ' . mb_encode_mimeheader('Demo SCHNITT & SEELE', 'UTF-8', 'B') . ' <' . $config['from'] . '>',
    'To: <' . $config['to'] . '>',
    // Address only: a display name could inject further recipients.
    'Reply-To: <' . $in['email'] . '>',
    'Subject: ' . mb_encode_mimeheader($subject, 'UTF-8', 'B'),
    'MIME-Version: 1.0',
    'Content-Type: text/plain; charset=UTF-8',
    'Content-Transfer-Encoding: base64',
];
$data = implode("\r\n", $headers) . "\r\n\r\n"
      . rtrim(chunk_split(base64_encode($body), 76, "\r\n")) . "\r\n";

/* ── Send via SMTP (implicit TLS, AUTH LOGIN) ── */
function smtp_expect($conn, int ...$codes): void
{
    $line = '';
    do {
        $chunk = fgets($conn, 1024);
        if ($chunk === false) {
            throw new RuntimeException('SMTP connection lost');
        }
        $line = $chunk;
    } while (isset($line[3]) && $line[3] === '-');
    if (!in_array((int) substr($line, 0, 3), $codes, true)) {
        throw new RuntimeException('SMTP expected ' . implode('/', $codes) . ', got ' . substr($line, 0, 3));
    }
}

function smtp_cmd($conn, string $cmd, int ...$codes): void
{
    $buf = $cmd . "\r\n";
    while ($buf !== '') {
        $n = fwrite($conn, $buf);
        if ($n === false || $n === 0) {
            throw new RuntimeException('SMTP write failed');
        }
        $buf = substr($buf, $n);
    }
    smtp_expect($conn, ...$codes);
}

try {
    $context = stream_context_create(['ssl' => ['verify_peer' => true, 'verify_peer_name' => true]]);
    $conn = stream_socket_client(
        'ssl://' . $config['smtp_host'] . ':' . (int) $config['smtp_port'],
        $errno,
        $errstr,
        15,
        STREAM_CLIENT_CONNECT,
        $context
    );
    if ($conn === false) {
        throw new RuntimeException("SMTP connect failed: $errstr ($errno)");
    }
    stream_set_timeout($conn, 15);
    smtp_expect($conn, 220);
    smtp_cmd($conn, 'EHLO ' . $fromDomain, 250);
    smtp_cmd($conn, 'AUTH LOGIN', 334);
    smtp_cmd($conn, base64_encode((string) $config['smtp_user']), 334);
    smtp_cmd($conn, base64_encode((string) $config['smtp_pass']), 235);
    smtp_cmd($conn, 'MAIL FROM:<' . $config['from'] . '>', 250);
    smtp_cmd($conn, 'RCPT TO:<' . $config['to'] . '>', 250, 251);
    smtp_cmd($conn, 'DATA', 354);
    // Base64 body and encoded headers never start a line with ".".
    smtp_cmd($conn, $data . '.', 250);
    fwrite($conn, "QUIT\r\n");
    fclose($conn);
} catch (RuntimeException $e) {
    fail_server($e->getMessage());
}

respond(200);
