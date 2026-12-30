/* Amiga Game Manager, a game launcher for the THEA1200: shows WHDLoad (.lha) and floppy (.adf) games from the USB stick and starts them. */
#define _GNU_SOURCE
#include <SDL.h>
#include <ctype.h>
#include <dirent.h>
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <glob.h>
#include <stdarg.h>
#include <stdint.h>
#include <sched.h>
#include <sys/mount.h>
#include <sys/prctl.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/statvfs.h>
#include <sys/syscall.h>
#include <sys/un.h>
#include <sys/vfs.h>
#include <sys/wait.h>
#include <linux/capability.h>
#include <unistd.h>
#define STB_IMAGE_IMPLEMENTATION
#define STBI_ONLY_PNG
#define STBI_ONLY_JPEG
#include "stb_image.h"
#define STB_TRUETYPE_IMPLEMENTATION
#include "stb_truetype.h"
#ifndef VERSION
#define VERSION "test"                                       /* build.sh gives the number from the file VERSION */
#endif

enum { W = 1280, H = 720, CW = 330, CH = 430, MAXG = 8000, KEEP = 9, DISKS = 20, AX = 12, AW = CW - 2 * AX, AH = 352, ROUND = 18, SLOTS = 4, TW = 140, TH = 105 };   /* a card is CW x CH; the cover on it is AW x AH, at AX, AX */
enum { ALL, FAVOURITES, WHDLOAD, ADF, FILTERS };
enum { ROW, TILES, LIST, VIEWS };                            /* the ways to look at the games */
enum { COLS = 5, TILEW = 128, TILEH = 147, PITCHX = 147, PITCHY = 164, TILETOP = 116, TILEROWS = 3, LINES = 13, LINEH = 39, LISTTOP = 120 };
#define PICK pick_of[look]                                    /* the colour of whatever is chosen, on every page */
enum { ANY = -1, UNKNOWN = -2, KINDS = 64 };                 /* the filter for the type of game: these, or a place in kinds */
/* the Amigas a floppy game can run on. Kickstarts without a path come from THEA1200/Kickstarts on the stick. */
enum { A500, A500PLUS, A1200, A500OLD, MACHINES };
static const struct { const char *key, *label, *rom, *cfg; } machines[MACHINES] = {
    { "a500", "Amiga 500, Kickstart 1.3", "/usr/share/amiberry/kickstarts/kick34005.A500", "chipset=ecs_agnus\nchipmem_size=1\nbogomem_size=2\ncpu_model=68000\n" },
    { "a500plus", "Amiga 500 Plus, Kickstart 2.04", "kick37175.A500", "chipset=ecs\nchipmem_size=2\nbogomem_size=0\ncpu_model=68000\n" },
    { "a1200", "Amiga 1200, Kickstart 3.1", "/usr/share/amiberry/kickstarts/kick40068.A1200", "chipset=aga\nchipmem_size=4\nbogomem_size=0\ncpu_model=68020\n" },
    { "a500old", "Amiga 500, Kickstart 1.2", "kick33180.A500", "chipset=ecs_agnus\nchipmem_size=1\nbogomem_size=2\ncpu_model=68000\n" } };
enum { AUTO, NORMAL, FAST, SLOW };                         /* SLOW: 7 MHz, for WHDLoad games */

/* The settings of a game, in the order of the page. The first two have their own places in Game; the others count from 0, which leaves it to AGM and the emulator. */
enum { S_SPEED, S_MODEL, S_EXACT, S_BLITTER, S_PAD, S_FIRE, S_PORT, S_KB, S_KX, S_KY, S_KL, S_KR, S_TV, S_PICTURE, S_PIXELS, S_LINES, S_ALL };
typedef struct {
    char *path, *file, *name, *cover, *nfo, *info, *about; /* file: name without .lha; info and about: from the .nfo */
    uint32_t *pic, *tile;                      /* CW x CH and TILEW x TILEH, made when near the selection */
    char *shot[2];                             /* pictures of the game itself, or 0 */
    uint64_t kinds;                            /* types of game, like Puzzle: one bit for each place in kinds */
    int saves;                                 /* one bit for each filled place */
    char *key; int hit;                        /* for the search: the name in plain letters, and how well it fits (0 best, -1 not at all) */
    int type, fav, speed, seen;                    /* type: WHDLOAD or ADF; speed: AUTO unless the player chose */
    /* the rest is for ADF. sure: the machine comes from the name or the player; stem: name before the disk number; total: 2 in "1 of 2" */
    int machine, sure, ndisks, total; char *stem;
    unsigned char set[S_ALL]; int home, homesure, mine, old;      /* home, homesure: machine and sure without a choice; mine: the player chose the machine; old: has choices in my games.txt, as before 0.28. */
    char *disk[DISKS]; int num[DISKS], in[DISKS]; unsigned sum[DISKS];      /* in: which .adf of a .zip; sum: the disk as it was before playing */
} Game;
typedef struct { char *file, *name; const char *entry, *end; } Db;

static Game *all[MAXG]; static int nall;       /* everything on the stick */
static Game *games[MAXG]; static int ngames, filter, kind = ANY;   /* what the filter lets through */
static char *kinds[KINDS]; static int nkinds, nread;     /* the types found so far; how many games had their .nfo read */
static Db *db; static int ndb; static char *dbtext;
static const char *here = "/tmp/whdcar", *mnt = "/tmp/mnt";
static char whd[600];                          /* .../THEA1200 on the stick */
static char msg[200]; static uint32_t msg_until;
enum { DUSK, GRID, COPPER, PLASMA, DISKETTES, THEMES };
enum { STANDARD, BLUE, GREY, DEMO, LOOKS }; static int look;       /* the last three themes change everything: square boxes, a font from the Amiga scene, their own background. STANDARD: one of the backgrounds below */
static const char *const looks[LOOKS] = { "standard", "blue", "grey", "demo" }; static const uint32_t pick_of[LOOKS] = { 0xffc2410c, 0xffff8800, 0xff5577aa, 0xffd01e78 };
static const char *const themes[THEMES] = { "dusk", "grid", "copper", "plasma", "disks" }; static int theme;     /* the first five themes, which only change the background */
static const char *const views[VIEWS] = { "carousel", "tiles", "list" }; static int view;
/* A game that was left with HOME. The emulator wrote its state to the folder snap, and can go on from there. */
static const char *snap = "/tmp/amiberry"; static Game *paused; static int kept; static uint32_t pausedpic[TW * TH];      /* kept: it is saved on the stick too */
static int page, panel, slot; static uint32_t slotpic[SLOTS][TW * TH];         /* the row of saved games */
static uint32_t *px, *back;

static void lg(const char *f, ...) {
    va_list a; va_start(a, f); printf("%.1f ", SDL_GetTicks() / 1000.0); vprintf(f, a); puts(""); fflush(stdout); va_end(a);
}
static char *fmt(const char *f, ...) {
    char *s; va_list a; va_start(a, f); if (vasprintf(&s, f, a) < 0) abort(); va_end(a); return s;
}
static void tell(const char *f, ...) {
    va_list a; va_start(a, f); vsnprintf(msg, sizeof msg, f, a); va_end(a); msg_until = SDL_GetTicks() + 6000; lg("message: %s", msg);
}
static char *readfile(const char *p, long max, long *len) {
    FILE *f = fopen(p, "rb"); if (!f) return 0;
    fseek(f, 0, SEEK_END); long n = ftell(f); rewind(f); if (n > max) n = max;
    char *b = malloc(n + 1); n = fread(b, 1, n, f); b[n] = 0; fclose(f); if (len) *len = n; return b;
}

/* ---------- the WHDLoad package's list of games ---------- */
static char *tagval(const char *a, const char *end, const char *tag) {
    char t[40]; int n = snprintf(t, sizeof t, "<%s>", tag);
    const char *s = memmem(a, end - a, t, n); if (!s) return 0; s += n;
    const char *e = memchr(s, '<', end - s); if (!e) return 0;
    char *o = malloc(e - s + 1), *q = o;
    static const char *ent[][2] = {{"&amp;","&"},{"&lt;","<"},{"&gt;",">"},{"&apos;","'"},{"&#39;","'"},{"&quot;","\""}};
    while (s < e) {
        unsigned i = 0;
        if (*s == '&') for (; i < 6; i++) if (!strncmp(s, ent[i][0], strlen(ent[i][0]))) { *q++ = *ent[i][1]; s += strlen(ent[i][0]); break; }
        if (*s != '&' && i == 0) *q++ = *s++; else if (i == 6) *q++ = *s++;
    }
    *q = 0;
    while (q > o && isspace((unsigned char)q[-1])) *--q = 0;
    s = o; while (isspace((unsigned char)*s)) s++;
    memmove(o, s, strlen(s) + 1); return o;
}
static int dbcmp(const void *a, const void *b) { return strcasecmp(((Db *)a)->file, ((Db *)b)->file); }
static void load_db(void) {
    char *p = fmt("%s/whdboot/game-data/whdload_db.xml", whd); long n = 0;
    dbtext = readfile(p, 64 << 20, &n); free(p); if (!dbtext) { lg("no game list"); return; }
    db = malloc(sizeof *db * 20000);
    for (char *s = dbtext; ndb < 20000 && (s = strstr(s, "<game filename=\"")); ) {
        s += 16; char *q = strchr(s, '"'), *e = strstr(s, "</game>"); if (!q || !e) break;
        char *t = fmt("<f>%.*s<", (int)(q - s), s);
        db[ndb].file = tagval(t, t + strlen(t), "f"); free(t);
        db[ndb].name = tagval(q, e, "name"); db[ndb].entry = q; db[ndb].end = e;
        if (db[ndb].file) ndb++;
        s = e;
    }
    qsort(db, ndb, sizeof *db, dbcmp); lg("game list: %d entries", ndb);
}
static Db *find_db(char *file) { Db k = { file }; return ndb ? bsearch(&k, db, ndb, sizeof k, dbcmp) : 0; }

static char *hw(const Db *b, const char *key) {              /* one KEY=value line of the game list */
    if (!b) return 0;
    char k[40]; int n = snprintf(k, sizeof k, "%s=", key);
    for (const char *s = b->entry; (s = memmem(s, b->end - s, k, n)); s += n)
        if (isspace((unsigned char)s[-1])) { s += n; return strndup(s, strcspn(s, "\r\n <")); }
    return 0;
}
static int is(char *v, const char *want) { int r = v && !strcasecmp(v, want); free(v); return r; }

/* ---------- finding the games ---------- */
static char *pretty(const char *f) {                       /* AlienBreed2_v1.2_AGA -> Alien Breed 2 */
    char *o = malloc(strlen(f) * 2 + 1), *q = o;
    for (const char *s = f; *s; s++) {
        if (*s == '_' && (s[1] == 'v' || s[1] == 'V') && isdigit((unsigned char)s[2])) break;
        if (*s == '_') { *q++ = ' '; continue; }
        if (s > f && isalnum((unsigned char)s[-1]) && ((isupper((unsigned char)*s) && islower((unsigned char)s[-1])) ||
            (isdigit((unsigned char)*s) && !isdigit((unsigned char)s[-1])))) *q++ = ' ';
        *q++ = *s;
    }
    *q = 0; return o;
}
typedef struct { char **name; int n; const char *dir; } Names;  /* a folder's file names, read once: asking the stick for each is slow */
static int scmp(const void *a, const void *b) { return strcasecmp(*(char **)a, *(char **)b); }
static Names names(const char *dir) {
    Names l = { 0, 0, dir }; int room = 0; DIR *d = opendir(dir); if (!d) return l;
    for (struct dirent *e; (e = readdir(d)); ) {
        if (*e->d_name == '.') continue;
        if (l.n == room) l.name = realloc(l.name, (room = room * 2 + 64) * sizeof *l.name);
        l.name[l.n++] = strdup(e->d_name);
    }
    closedir(d); if (l.n) qsort(l.name, l.n, sizeof *l.name, scmp); return l;
}
static void names_free(Names *l) { while (l->n) free(l->name[--l->n]); free(l->name); }
static char *beside(const Names *l, const char *file, const char *const *ext) {      /* capitals don't matter */
    for (; l->n && *ext; ext++) {
        char *p = fmt("%s%s", file, *ext), **q = bsearch(&p, l->name, l->n, sizeof *l->name, scmp); free(p);
        if (q) return fmt("%s/%s", l->dir, *q);
    }
    return 0;
}
/* The types that the LaunchBox database uses. A type is the last part of an .nfo's first line; parts can be missing, so these tell a type from a maker. */
static const char *const known[] = { "Action", "Adventure", "Beat 'em Up", "Board Game", "Casino", "Compilation", "Construction and Management Simulation", "Education", "Fighting", "Flight Simulator", "Horror", "Life Simulation", "MMO", "Music", "Party", "Pinball", "Platform", "Puzzle", "Quiz", "Racing", "Role-Playing", "Sandbox", "Shooter", "Sports", "Stealth", "Strategy", "Vehicle Simulation", "Visual Novel", 0 };
static int kind_of(const char *s, int n, int sure) {          /* the place in kinds, or -1. sure: take a word that is not in the list too */
    const char *name = 0; for (int i = 0; known[i] && !name; i++) if ((int)strlen(known[i]) == n && !strncasecmp(known[i], s, n)) name = known[i];
    if (!n || (!name && !sure)) return -1;
    for (int i = 0; i < nkinds; i++) if ((int)strlen(kinds[i]) == n && !strncasecmp(kinds[i], s, n)) return i;
    if (nkinds == KINDS) return -1;
    kinds[nkinds] = name ? strdup(name) : strndup(s, n); return nkinds++;
}
static void find_kinds(Game *g) {                          /* "date  \u00b7  maker  \u00b7  Action, Puzzle" */
    static const char dot[] = "\xc2\xb7"; const char *s = g->info, *q; int parts = 1; if (!s) return;
    while ((q = strstr(s, dot))) { s = q + 2; parts++; }
    for (; *s; s += *s == ',') { s += strspn(s, " "); int n = strcspn(s, ","), l = n; while (l && s[l - 1] == ' ') l--; int k = kind_of(s, l, parts > 2); if (k >= 0) g->kinds |= 1ull << k; s += n; }
}
static void note(Game *g, char *s) {                       /* line 1: year, maker, kind; the rest: what the game is about */
    if (!s) return;
    if (!strncmp(s, "\xef\xbb\xbf", 3)) s += 3;
    g->info = s; s += strcspn(s, "\r\n"); int more = *s; *s = 0; find_kinds(g); if (!more) return;
    s++; while (isspace((unsigned char)*s)) s++;
    if (*s) g->about = s;
    for (; *s; s++) if (*s == '\r' || *s == '\n' || *s == '\t') *s = ' ';
}
/* "Turrican (Disk 1 of 2)[cr]" is disk 1 of "Turrican[cr]". Gives the disk number, or 0. "Get covers and details" has the same rule. */
static int disk_part(const char *f, char *base, int *stem, int *total) {   /* stem: length of the part before the disk tag */
    static const char sep[] = " _.-"; *stem = *total = 0;
    for (const char *s = f; *s; s++) {
        if (strncasecmp(s, "disk", 4) && strncasecmp(s, "disc", 4) && strncasecmp(s, "dsk", 3)) continue;
        if (s > f && isalpha((unsigned char)s[-1]) && !(islower((unsigned char)s[-1]) && *s == 'D' && islower((unsigned char)s[1]))) continue;
        const char *e = s + (tolower((unsigned char)s[1]) == 's' ? 3 : 4), *a = s; int n = 0; e += strspn(e, sep);
        if (isdigit((unsigned char)*e)) { for (int i = 0; i < 2 && isdigit((unsigned char)*e); i++) n = n * 10 + *e++ - '0'; if (isdigit((unsigned char)*e)) continue; }
        else if (strchr("abcdefABCDEF", *e) && *e && !isalnum((unsigned char)e[1])) n = tolower((unsigned char)*e++) - 'a' + 1;
        if (!n) continue;
        const char *o = e + strspn(e, " "); if (!strncasecmp(o, "of", 2)) { o += 2; o += strspn(o, " "); if (isdigit((unsigned char)*o)) { e = o + strspn(o, "0123456789"); *total = atoi(o); } }
        if (*e == ')' || *e == ']') e++;
        while (*e == '(' && strchr(e, ')')) e = strchr(e, ')') + 1;          /* "(Data)" and the like name the disk, not the game */
        if (a > f && (a[-1] == '(' || a[-1] == '[')) a--;
        while (a > f && strchr(sep, a[-1])) a--;
        if (a == f) return 0;
        sprintf(base, "%.*s%s", (int)(a - f), f, e); *stem = a - f; return n;
    }
    return 0;
}
/* What the name says about the Amiga it needs: "(AGA)", "[KS1.2]" and so on. "[f AGA]" is a game mended to work on AGA too, so it says nothing. */
static int machine_of(const char *name, const char *dir, int *sure) {
    static const struct { const char *tag; int m; } tags[] = { { "[KS1.2", A500OLD }, { "[KS1.3", A500 }, { "[KS2", A500PLUS }, { "[KS3", A1200 },
        { "(A1200", A1200 }, { "(A4000", A1200 }, { "(A500+", A500PLUS }, { "(A600", A500PLUS } };
    *sure = 1;
    for (int i = 0; i < 8; i++) if (strcasestr(name, tags[i].tag)) return tags[i].m;
    for (const char *s = name; (s = strstr(s, "AGA")); s += 3) if (!((s - name >= 3 && !strncmp(s - 3, "[f ", 3)) || isalpha((unsigned char)s[3]))) return A1200;
    if (strstr(dir, "AGA")) return A1200;
    *sure = 0; return A500;
}
static void add_disk(const char *dir, char *path, const char *f, int from) {   /* from: the first game of this folder */
    char *stem = strndup(f, strlen(f) - 4), *base = strdup(stem); int pre, total, n = disk_part(stem, base, &pre, &total); Game *g = 0;
    if (n) for (int i = from; i < nall && !g; i++) if (all[i]->type == ADF && all[i]->num[0] && !strcasecmp(all[i]->file, base)) {
        g = all[i]; for (int k = 0; k < g->ndisks; k++) if (g->num[k] == n) { g = 0; break; }
    }
    if (!g) {
        g = calloc(1, sizeof *g); g->type = ADF; g->path = path; g->file = base; g->total = total; g->machine = machine_of(base, dir, &g->sure);
        if (n) g->stem = strndup(stem, pre);
        char *t = strdup(base); int l = strcspn(t, "(["); if (l) t[l] = 0;
        for (l = strlen(t); l && strchr(" _-", t[l - 1]); ) t[--l] = 0;
        if (strchr(t, ' ')) { for (char *c = t; *c; c++) if (*c == '_') *c = ' '; g->name = t; } else { g->name = pretty(t); free(t); }
        all[nall++] = g;
    } else free(base);
    free(stem); if (g->ndisks == DISKS) return;
    int k = g->ndisks++; for (; k && g->num[k - 1] > n; k--) { g->num[k] = g->num[k - 1]; g->disk[k] = g->disk[k - 1]; }
    g->num[k] = n; g->disk[k] = path;
}
/* Collections often keep only the disks that differ: "(Disk 1 of 2)[t]" goes with a plain "(Disk 2 of 2)". So take a missing disk from a set
   that is alike up to the disk number, and leave out sets that have no first disk of their own. */
static int stemcmp(const void *a, const void *b) { return strcasecmp((*(Game **)a)->stem, (*(Game **)b)->stem); }
static void complete_sets(int from) {
    Game **v = malloc((nall - from + 1) * sizeof *v); int n = 0;
    for (int i = from; i < nall; i++) if (all[i]->stem) v[n++] = all[i];
    qsort(v, n, sizeof *v, stemcmp);
    for (int a = 0, b; a < n; a = b) {
        int first = 0; for (b = a; b < n && !strcasecmp(v[b]->stem, v[a]->stem); b++) first |= v[b]->num[0] == 1;
        for (int i = a; i < b; i++) if (v[i]->num[0] == 1) for (int d = 2; d <= v[i]->total && d <= DISKS; d++) {
            Game *g = v[i]; int k = 0; while (k < g->ndisks && g->num[k] < d) k++;
            if (k < g->ndisks && g->num[k] == d) continue;
            char *found = 0; for (int j = a; j < b && !found; j++) for (int q = 0; q < v[j]->ndisks; q++) if (v[j]->num[q] == d) { found = v[j]->disk[q]; break; }
            if (!found || g->ndisks == DISKS) continue;
            for (int q = g->ndisks++; q > k; q--) { g->num[q] = g->num[q - 1]; g->disk[q] = g->disk[q - 1]; }
            g->num[k] = d; g->disk[k] = found;
        }
        if (first) for (int i = a; i < b; i++) if (v[i]->num[0] != 1) v[i]->type = -1;
    }
    for (int i = 0; i < n; i++) { free(v[i]->stem); v[i]->stem = 0; }        /* this folder is done: the one around it must not mix with it */
    free(v); n = from; for (int i = from; i < nall; i++) if (all[i]->type != -1) all[n++] = all[i];
    nall = n;
}
static void scan(const char *dir, const Names *covers, int depth, int zips) {     /* zips: a .zip here holds a floppy */
    static const char *const pics[] = { ".jpg", ".png", ".jpeg", 0 }, *const nfo[] = { ".nfo", 0 },
        *const shots[2][4] = { { ".screenshot1.jpg", ".screenshot1.png", ".screenshot1.jpeg", 0 }, { ".screenshot2.jpg", ".screenshot2.png", ".screenshot2.jpeg", 0 } };
    Names l = names(dir); int from = nall;
    for (int k = 0; k < l.n && nall < MAXG; k++) {
        const char *f = l.name[k]; char *p = fmt("%s/%s", dir, f); struct stat st; int n = strlen(f);
        if (n > 4 && !strcasecmp(f + n - 4, ".lha")) {
            Game *g = calloc(1, sizeof *g); g->type = WHDLOAD; g->path = p; g->file = strndup(f, n - 4);
            Db *b = find_db(g->file);
            g->name = b && b->name && *b->name ? strdup(b->name) : pretty(g->file);
            all[nall++] = g; continue;
        }
        if (n > 4 && (!strcasecmp(f + n - 4, ".adf") || (zips && !strcasecmp(f + n - 4, ".zip")))) { add_disk(dir, p, f, from); continue; }
        const char *dot = strrchr(f, '.');                       /* files have an ending, so only the rest needs a look */
        if (depth && (!dot || strlen(dot) > 5 || isdigit((unsigned char)dot[1]) || strchr(dot, ' ')) && !stat(p, &st) && S_ISDIR(st.st_mode)) scan(p, covers, depth - 1, zips || !strcasecmp(f, "ADF"));
        free(p);
    }
    complete_sets(from);
    for (int k = from; k < nall; k++) {
        Game *g = all[k]; if (g->seen) continue;
        g->seen = 1;
        if (!(g->cover = beside(&l, g->file, pics)) && !(g->cover = beside(covers, g->file, pics))) g->cover = beside(covers, g->name, pics);
        if (!(g->nfo = beside(&l, g->file, nfo))) g->nfo = beside(covers, g->file, nfo);
        for (int i = 0, n = 0; i < 2; i++) { char *p = beside(&l, g->file, shots[i]); if (!p) p = beside(covers, g->file, shots[i]); if (p) g->shot[n++] = p; }
    }
    names_free(&l);
}
static int gcmp(const void *a, const void *b) { return strcasecmp((*(Game **)a)->name, (*(Game **)b)->name); }
static void read_note(Game *g) { if (g->nfo && !g->info) note(g, readfile(g->nfo, 4000, 0)); }
/* The type filter needs the .nfo of every game. They are read a few at a time while the launcher is waiting, and the rest when the filter opens. */
static int read_notes(unsigned ms) { uint32_t t = SDL_GetTicks(); while (nread < nall && (!ms || SDL_GetTicks() - t < ms)) read_note(all[nread++]); return nread < nall; }
static void find_games(void) {
    static const char *const dirs[] = { "WHDLoad", "ADF", "Games", "Demos", "Programs" };
    for (int u = 0; u < 4 && !*whd; u++) {
        snprintf(whd, sizeof whd, "%s/usb%d/THEA1200", mnt, u);
        char *p = fmt("%s/whdboot/boot-data.zip", whd); if (access(p, R_OK)) *whd = 0; free(p);
    }
    load_db();
    for (int u = 0; u < 4; u++) {
        char *c = fmt("%s/usb%d/Covers", mnt, u); Names covers = names(c);
        for (int i = 0; i < 5; i++) { char *p = fmt("%s/usb%d/%s", mnt, u, dirs[i]); scan(p, &covers, 3, i == 1); free(p); }
        names_free(&covers); free(c);
    }
    qsort(all, nall, sizeof *all, gcmp); int n = 0; for (int i = 0; i < nall; i++) n += all[i]->type == ADF;
    lg("%d games, %d of them on floppy, package: %s", nall, n, *whd ? whd : "missing");
}

/* ---------- the stick is only open for writing while something is written ----------
   Linux marks a FAT32 stick as in use for as long as it can be written to, even when all is saved. When the power goes off then, Windows finds
   that mark and wants to scan and fix the stick. Read-only takes the mark away. exFAT needs none of this: there, a sync clears the mark. */
static int stick_shut; static uint32_t stick_used;           /* stick_used: when something was last written */
static int stick_mode(int shut) {                            /* 1: done, 0: no FAT32 stick, -1: not possible now */
    int done = 0;
    for (int u = 0; u < 4; u++) {
        char *p = fmt("%s/usb%d", mnt, u), *a = fmt("%s/AGM Data", p); struct statfs fs; struct statvfs v; unsigned long keep = 0;
        if (!access(a, F_OK) && !statfs(p, &fs) && fs.f_type == 0x4d44 && !statvfs(p, &v) && (v.f_flag & ST_RDONLY ? 0 : 1) == shut) {
            static const unsigned long flag[][2] = { { ST_NOSUID, MS_NOSUID }, { ST_NODEV, MS_NODEV }, { ST_NOEXEC, MS_NOEXEC }, { ST_SYNCHRONOUS, MS_SYNCHRONOUS }, { ST_NOATIME, MS_NOATIME }, { ST_NODIRATIME, MS_NODIRATIME }, { ST_RELATIME, MS_RELATIME } };
            for (int i = 0; i < 7; i++) if (v.f_flag & flag[i][0]) keep |= flag[i][1];
            if (mount("none", p, 0, MS_REMOUNT | keep | (shut ? MS_RDONLY : 0), "")) { lg("the stick could not be %s: %s", shut ? "closed" : "opened", strerror(errno)); done = -1; } else if (!done) done = 1;
        }
        free(p); free(a);
    }
    return done;
}
static void stick_open(void) {                               /* before anything is written */
    if (stick_shut > 0) { int ok = stick_mode(0); lg("stick open for writing: %s", ok > 0 ? "yes" : "no"); }
    stick_shut = 0; stick_used = SDL_GetTicks();
}
static void stick_close(void) { if (!stick_shut) stick_shut = stick_mode(1) > 0 ? 1 : -1; }      /* -1: not possible, so not again until the next write */
/* ---------- what the player chose: kept in a text file on the stick ---------- */
static char *own_file(const char *name, int mode) {          /* in the folder AGM Data on the stick */
    for (int u = 0; u < 4; u++) { char *d = fmt("%s/usb%d/AGM Data", mnt, u); int ok = !access(d, mode); char *p = ok ? fmt("%s/%s", d, name) : 0; free(d); if (p) return p; }
    return 0;
}
static int told;                                             /* that the screen can go black: 0 not yet, 1 with the game that starts now, 2 before */
static int usual;                                            /* the speed for all games, from a line "normal *" */
static void load_choices(void) {
    for (int i = 0; i < nall; i++) { all[i]->home = all[i]->machine; all[i]->homesure = all[i]->sure; }
    char *p = own_file("my games.txt", R_OK), *t = p ? readfile(p, 1 << 20, 0) : 0; free(p); if (!t) return;
    for (char *l = strtok(t, "\r\n"); l; l = strtok(0, "\r\n")) {
        char *n = strchr(l, ' '); if (!n) continue;
        *n++ = 0;
        if (!strcmp(n, "*") && !strcmp(l, "black-screen-told")) told = 2;
        if (!strcmp(n, "*")) for (int i = 0; i < THEMES; i++) if (!strcmp(l, themes[i])) theme = i;
        if (!strcmp(n, "*")) for (int i = 0; i < LOOKS; i++) if (!strcmp(l, looks[i])) look = i;
        if (!strcmp(n, "*")) for (int i = 0; i < VIEWS; i++) if (!strcmp(l, views[i])) view = i;
        if (!strcmp(n, "*")) { if (!strcmp(l, "normal")) usual = NORMAL; else if (!strcmp(l, "fast")) usual = FAST; continue; }
        for (int i = 0; i < nall; i++) if (!strcasecmp(all[i]->file, n) ) {
            if (!strcmp(l, "normal")) all[i]->speed = NORMAL, all[i]->old = 1; else if (!strcmp(l, "fast")) all[i]->speed = FAST, all[i]->old = 1;
            else if (!strcmp(l, "favourite")) all[i]->fav = 1;
            else for (int m = 0; m < MACHINES; m++) if (!strcmp(l, machines[m].key)) { all[i]->machine = m; all[i]->sure = all[i]->mine = all[i]->old = 1; }
        }
    }
    free(t);
}
/* Changes one line and leaves the others alone, so games that are not on the stick today keep theirs. */
static int save_choice(const char *drop, const char *add, const char *file) {        /* drop: the words that go, like "|fast|normal|" */
    stick_open(); char *p = own_file("my games.txt", W_OK); if (!p) return 0;
    char *t = readfile(p, 1 << 20, 0), *tmp = fmt("%s.new", p); FILE *f = fopen(tmp, "wb"); int ok = f != 0;
    if (f) {
        if (t) for (char *l = strtok(t, "\r\n"); l; l = strtok(0, "\r\n")) {
            char *n = strchr(l, ' '), *w = n ? fmt("|%.*s|", (int)(n - l), l) : 0; int gone = n && !strcasecmp(n + 1, file) && strstr(drop, w); free(w);
            if (gone) continue;
            fprintf(f, "%s\r\n", l);
        }
        if (add) fprintf(f, "%s %s\r\n", add, file);
        ok = !ferror(f) && !fflush(f) && !fsync(fileno(f)); ok &= !fclose(f); ok = ok && !rename(tmp, p);
    }
    free(t); free(tmp); free(p); return ok;
}
/* Fast: a WHDLoad game gets all the speed the THEA1200 has, a floppy game gets faster drives. The WHDLoad package's list knows which games need a certain speed. */
static int slow_can(const Game *g) {                         /* 7 MHz means a 68000, which no AGA game runs on */
    return g->type == WHDLOAD && !strstr(g->file, "AGA") && !strstr(g->file, "CD32") && !is(hw(find_db(g->file), "CHIPSET"), "AGA");
}
static int speed_of(const Game *g) {
    if (g->speed == SLOW) return slow_can(g) ? SLOW : NORMAL;
    if (g->speed || usual) return g->speed ? g->speed : usual;
    Db *b = g->type == WHDLOAD ? find_db(g->file) : 0; char *clock = hw(b, "CLOCK"); int slow = (clock && strcasecmp(clock, "MAX")) || is(hw(b, "CPU_EXACT"), "TRUE");
    free(clock); return slow ? NORMAL : FAST;
}
/* ---------- the settings of one game: a text file for each game that has any, in AGM Data/Game settings on the stick ----------
   Lines that aren't ours go to the emulator as they are, after AGM's own, so that they win. ; or # starts a remark. */
static const char *const none_on_off[] = { "", "on", "off", 0 }, *const pad_key[] = { "", "joystick", "cd32", 0 }, *const fire_key[] = { "", "hold", "always", 0 }, *const port_key[] = { "", "mouse", "gamepad", 0 },
    *const tv_key[] = { "", "50", "60", 0 }, *const whole_key[] = { "", "whole", 0 }, *const pixel_key[] = { "", "sharp", 0 }, *const on_key[] = { "", "on", 0 },
    /* what a button can be: the emulator's own names, but for jump */
    *const button_key[] = { "", "jump", "Space", "Return", "ESC", "Tab", "Help", "P", "M", "Y", "N", "1", "2", "3", "F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "CTRL", "Left Alt", "Left Shift", "Left Amiga", "Del", "Cursor Up", "Cursor Down", "Cursor Left", "Cursor Right", 0 };
static const struct { const char *key; const char *const *val; } setting[S_ALL] = { { "speed", 0 }, { "model", 0 }, { "exact timing", none_on_off }, { "fast blitter", none_on_off }, { "gamepad", pad_key }, { "autofire", fire_key }, { "second port", port_key },
    { "button b", button_key }, { "button x", button_key }, { "button y", button_key }, { "button l", button_key }, { "button r", button_key }, { "tv", tv_key }, { "picture", whole_key }, { "pixels", pixel_key }, { "scanlines", on_key } };
static const char *const button_of[] = { "b", "x", "y", "leftshoulder", "rightshoulder" };      /* from S_KB on, as the emulator calls them */
static int setting_of(const char *key) { for (int i = 0; i < S_ALL; i++) if (!strcasecmp(key, setting[i].key)) return i; return -1; }
static const char *const remark[] = { "; Settings for this game in Amiga Game Manager. To change them there, hold A or Enter on the game.", "; Below this line you can add settings for the emulator, such as ntsc=true" };
static char *settings_file(const Game *g, int mode) {
    char *d = own_file("Game settings", mode), *p; if (!d) return 0;
    p = fmt("%s/%s.txt", d, g->file); free(d); return p;
}
/* Takes the next line apart: 0 at the end, 1 a setting of ours, 2 one for the emulator, 3 an empty line or a remark. l is the line without spaces around it or its =. */
static int next_setting(char **at, char *l, int room, char *key, char *val) {
    if (!*at || !**at) return 0;
    char *s = *at; int n = strcspn(s, "\r\n"); *at = s + n + (s[n] == '\r' && s[n + 1] == '\n') + !!s[n];
    if (n > 2 && !memcmp(s, "\xef\xbb\xbf", 3)) s += 3, n -= 3;      /* Windows' Notepad can put this at the start */
    while (n && isspace((unsigned char)*s)) s++, n--;
    while (n && isspace((unsigned char)s[n - 1])) n--;
    snprintf(l, room, "%.*s", n, s); *key = *val = 0; char *is_ = strchr(l, '='); if (*l == ';' || *l == '#' || !is_ || n >= room) return 3;
    int k = is_ - l; while (k && isspace((unsigned char)l[k - 1])) k--;
    is_++; while (isspace((unsigned char)*is_)) is_++;
    l[k] = '='; memmove(l + k + 1, is_, strlen(is_) + 1);     /* "tv = 60" becomes "tv=60" */
    snprintf(key, 40, "%.*s", k, l); snprintf(val, 40, "%s", l + k + 1);
    if (!strcasecmp(key, "shape")) { *l = 0; return 3; }     /* only in 0.27-test-4, and it did nothing: forget it */
    return setting_of(key) >= 0 ? 1 : 2;
}
static void load_settings(void) {
    char *d = own_file("Game settings", R_OK); DIR *dir = d ? opendir(d) : 0; struct dirent *e; char l[500], key[40], val[40];
    while (dir && (e = readdir(dir))) {
        int n = strlen(e->d_name) - 4; if (n < 1 || strcasecmp(e->d_name + n, ".txt")) continue;
        char *p = fmt("%s/%s", d, e->d_name), *t = 0;
        for (int i = 0; i < nall; i++) if ((int)strlen(all[i]->file) == n && !strncasecmp(all[i]->file, e->d_name, n)) {
            Game *g = all[i]; if (!t && !(t = readfile(p, 1 << 16, 0))) break;
            char *at = t; for (int k; (k = next_setting(&at, l, sizeof l, key, val)); ) if (k == 1) {
                int which = setting_of(key);
                if (which == S_SPEED) g->speed = !strcasecmp(val, "normal") ? NORMAL : !strcasecmp(val, "fast") ? FAST : atoi(val) == 7 ? SLOW : AUTO;
                else if (which == S_MODEL) { for (int m = 0; m < MACHINES; m++) if (!strcasecmp(val, machines[m].key)) { g->machine = m; g->sure = g->mine = 1; } }
                else { if (which == S_TV) val[2] = 0; g->set[which] = 0; for (int v = 1; setting[which].val[v]; v++) if (!strcasecmp(val, setting[which].val[v])) g->set[which] = v; }      /* "60 Hz" will do too */
            }
        }
        free(t); free(p);
    }
    if (dir) closedir(dir);
    free(d);
}
static int has_settings(const Game *g) { for (int i = 0; i < S_ALL; i++) if (g->set[i]) return 1; return g->speed || g->mine; }
/* Writes the file again with what is chosen now and every other line as it was. Without anything left in it, the file goes. */
static int save_settings(Game *g) {
    char l[500], key[40], val[40]; stick_open(); char *p = own_file("", W_OK), *d = p ? fmt("%sGame settings", p) : 0; free(p); if (!d) return 0;
    mkdir(d, 0755); free(d); if (!(p = settings_file(g, W_OK))) return 0;
    char *t = readfile(p, 1 << 16, 0), *tmp = fmt("%s.new", p), *at = t; int ok, rest = 0;
    for (int k; (k = next_setting(&at, l, sizeof l, key, val)); ) if (k != 1 && *l && strcmp(l, remark[0]) && strcmp(l, remark[1])) rest = 1;
    if (!has_settings(g) && !rest) ok = !unlink(p) || errno == ENOENT;
    else {
        FILE *f = fopen(tmp, "wb"); ok = f != 0;
        if (f) {
            fprintf(f, "%s\r\n", remark[0]);
            if (g->speed) fprintf(f, "speed=%s\r\n", g->speed == FAST ? "fast" : g->speed == SLOW ? "7 MHz" : "normal");
            if (g->mine) fprintf(f, "model=%s\r\n", machines[g->machine].key);
            for (int i = 0; i < S_ALL; i++) if (g->set[i]) fprintf(f, "%s=%s\r\n", setting[i].key, setting[i].val[g->set[i]]);
            fprintf(f, "\r\n%s\r\n", remark[1]); at = t;
            int k; for (char *was = at; (k = next_setting(&at, l, sizeof l, key, val)); was = at) {
                if (k == 1 || !*l || !strcmp(l, remark[0]) || !strcmp(l, remark[1])) continue;
                if (!memcmp(was, "\xef\xbb\xbf", 3)) was += 3;
                fprintf(f, "%.*s\r\n", (int)strcspn(was, "\r\n"), was);
            }
            ok = !ferror(f) && !fflush(f) && !fsync(fileno(f)); ok &= !fclose(f); ok = ok && !rename(tmp, p);
        }
    }
    if (ok && g->old) { save_choice("|normal|fast|a500|a500plus|a1200|a500old|", 0, g->file); g->old = 0; }      /* the file has them now */
    free(t); free(tmp); free(p); return ok;
}
static void add_exact(FILE *f, const Game *g, int on) {     /* the emulator has a wholly exact 68000 but no such 68020: asked for that, it stops at once (signal 6). There the memory and the blitter are exact. */
    int m68000 = g->type == ADF ? g->machine != A1200 : speed_of(g) == SLOW;
    fprintf(f, "cpu_cycle_exact=%s\ncpu_memory_cycle_exact=%s\nblitter_cycle_exact=%s\n", on && m68000 ? "true" : "false", on ? "true" : "false", on ? "true" : "false");
}
/* The end of the emulator's settings for a game: what the player chose, over what AGM wrote before. */
static void add_settings(FILE *f, const Game *g) {
    char l[500], key[40], val[40], *p = settings_file(g, R_OK), *t = p ? readfile(p, 1 << 16, 0) : 0, *at = t;
    const unsigned char *v = g->set;
    if (v[S_EXACT]) add_exact(f, g, v[S_EXACT] == 1);
    if (v[S_EXACT] == 1) fprintf(f, "cpu_speed=real\n");      /* exact timing at full speed makes no sense */
    if (v[S_BLITTER]) fprintf(f, "immediate_blits=%s\n", v[S_BLITTER] == 1 ? "true" : "false");
    if (v[S_PAD]) fprintf(f, "joyport1mode=%s\n", v[S_PAD] == 1 ? "djoy" : "cd32joy");
    if (v[S_FIRE]) fprintf(f, "joyport1autofire=%s\n", v[S_FIRE] == 1 ? "normal" : "always");
    if (v[S_PORT]) fprintf(f, "joyport0=%s\njoyport0mode=%s\n", v[S_PORT] == 1 ? "mouse0" : "joy1", v[S_PORT] == 1 ? "mousenowheel" : "djoy");
    /* the emulator takes these only after joyport1, which stands higher up */
    for (int i = 0; i < 5; i++) if (v[S_KB + i]) fprintf(f, "joyport1_amiberry_custom_none_%s=%s\n", button_of[i], v[S_KB + i] == 1 ? "Joy2 Up" : button_key[v[S_KB + i]]);
    if (v[S_TV]) fprintf(f, "ntsc=%s\n", v[S_TV] == 2 ? "true" : "false");
    if (v[S_PICTURE]) fprintf(f, "amiberry.gfx_auto_crop=false\n");
    if (v[S_PIXELS]) fprintf(f, "amiberry.scaling_method=0\n");
    if (v[S_LINES]) fprintf(f, "gfx_linemode=scanlines\n");
    for (int k; (k = next_setting(&at, l, sizeof l, key, val)); ) if (k == 2) { fprintf(f, "%s\n", l); lg("own setting: %s", l); }
    free(t); free(p);
}
static int in_show(const Game *g, int to) { return to == ALL || (to == FAVOURITES ? g->fav : g->type == to); }
static int in_kind(const Game *g, int k) { return k == ANY || (k == UNKNOWN ? !g->kinds : g->kinds >> k & 1); }
/* ---------- searching by name. Capitals, accents, spaces and signs don't matter: "rtype" and "r type" both find R-Type ---------- */
enum { ASK = 32, FITS = 3 };
static char query[ASK], ask[ASK]; static int asklen;         /* query: the search that the games are shown by, or empty; ask: what is being typed on the search page */
static Game *found[MAXG]; static int nfound;                 /* what fits ask, best first */
static char *plain_name(const char *s) {                     /* "Pok\xc3\xa9mon: It's 2" -> "pokemon its 2" */
    static const char latin[] = "aaaaaaaceeeeiiiidnooooo ouuuuytsaaaaaaaceeeeiiiidnooooo ouuuuyty";      /* U+00C0 to U+00FF */
    char *o = malloc(strlen(s) + 1), *q = o;
    while (*s) {
        int c = (unsigned char)*s++; if (c >= 0xc0) { int more = *s & 0x3f; c = c == 0xc3 && *s ? latin[more] : ' '; while ((*s & 0xc0) == 0x80) s++; }
        if (c < 128 && isalnum(c)) *q++ = tolower(c); else if (c != '\'' && q > o && q[-1] != ' ') *q++ = ' ';
    }
    if (q > o && q[-1] == ' ') q--;
    *q = 0; return o;
}
static int fits(const char *key, const char *what, int n) {  /* 0: the name starts with it, 1: a word does, 2: it is somewhere, -1: no. Spaces are skipped on both sides */
    int best = -1;
    for (const char *k = key; *k; k++) {
        if (*k == ' ') continue;
        const char *a = k; int i = 0; while (i < n) { if (what[i] == ' ') i++; else if (*a == ' ') a++; else if (*a && *a == what[i]) a++, i++; else break; }
        if (i < n) continue;
        if (k == key) return 0;
        if (k[-1] == ' ') return 1;
        best = 2;
    }
    return best;
}
static int fits_words(const char *key, const char *what) {   /* all together, or else each word on its own, in any order */
    int r = fits(key, what, strlen(what)); if (r >= 0) return r;
    for (; *what; what += strspn(what, " ")) { int n = strcspn(what, " "); if (fits(key, what, n) < 0) return -1; what += n; }
    return 2;
}
static void look_for(const char *text) {                     /* fills in hit for every game, and found */
    char *w = plain_name(text); nfound = 0;
    for (int i = 0; i < nall; i++) { Game *g = all[i]; if (!g->key) g->key = plain_name(g->name); g->hit = *w ? fits_words(g->key, w) : -1; }
    for (int f = 0; f < FITS; f++) for (int i = 0; i < nall; i++) if (all[i]->hit == f) found[nfound++] = all[i];
    free(w);
}
static int in_search(const Game *g) { return !*query || g->hit >= 0; }
static int count(int to, int k) { int n = 0; for (int i = 0; i < nall; i++) n += in_search(all[i]) && in_show(all[i], to) && in_kind(all[i], k); return n; }
static void forget(uint32_t **p) { free(*p); *p = 0; }
static int set_filter(int to, Game *keep) {                  /* gives the place of keep in the new list */
    int at = 0; filter = to; ngames = 0;
    for (int f = 0; f < (*query ? FITS : 1); f++) for (int i = 0; i < nall; i++) {      /* a search has the best ones first */
        Game *g = all[i]; if (*query && g->hit != f) continue;
        if (g == keep) at = ngames;                          /* or the next one, if keep itself is left out */
        if (in_show(g, to) && in_kind(g, kind)) games[ngames++] = g; else { forget(&g->pic); forget(&g->tile); }
    }
    if (*query) for (int i = 0; i < nall; i++) if (all[i]->hit < 0) { forget(&all[i]->pic); forget(&all[i]->tile); }
    return at < ngames ? at : ngames ? ngames - 1 : 0;
}

static char *slot_file(const Game *g, int n, const char *end) { char *t = fmt("Saved games/%s/%d.%s", g->file, n + 1, end), *p = own_file(t, R_OK); free(t); return p; }
static void find_saves(Game *g) { g->saves = 0; for (int i = 0; i < SLOTS; i++) { char *p = slot_file(g, i, "uss"); if (p && !access(p, R_OK)) g->saves |= 1 << i; free(p); } }
static void all_saves(void) {                                /* only looks inside the folders that are there */
    char *d = own_file("Saved games", R_OK); if (!d) return;
    Names l = names(d); for (int i = 0; i < nall; i++) if (l.n && bsearch(&all[i]->file, l.name, l.n, sizeof *l.name, scmp)) find_saves(all[i]);
    names_free(&l); free(d);
}

/* ---------- drawing, all in memory ---------- */
static stbtt_fontinfo font[2];
typedef struct { int key, w, h, x, y, adv; uint8_t *bm; } Glyph;
static Glyph cache[4096];
static stbtt_fontinfo amiga[2]; static int has_amiga;         /* the font of the other looks. Without it they use the standard one */
static int px_size(int size) { return !look || !has_amiga ? size : size <= 17 ? 16 : size <= 25 ? 20 : size <= 31 ? 24 : 32; }      /* its pixels are only sharp at some sizes */
static void forget_glyphs(void) { for (int i = 0; i < 4096; i++) { if (cache[i].bm) stbtt_FreeBitmap(cache[i].bm, 0); cache[i] = (Glyph){ 0 }; } }
static void load_amiga(void) {                               /* straight from the stick, and kept in memory */
    static int tried; if (tried++) return;
    for (int i = 0; i < 2; i++) {
        char *p = own_file(i ? "microknight-bold.ttf" : "microknight.ttf", R_OK), *d = p ? readfile(p, 4 << 20, 0) : 0; free(p);
        if (!d || !stbtt_InitFont(&amiga[i], (uint8_t *)d, 0)) { lg("the Amiga font is missing"); return; }
    }
    has_amiga = 1;
}
static Glyph *glyph(int f, int size, int c) {
    size = px_size(size); const stbtt_fontinfo *from = look && has_amiga && stbtt_FindGlyphIndex(&amiga[f], c) ? &amiga[f] : &font[f];
    int key = (c << 9 | size << 1 | f) + 1; Glyph *g = &cache[(unsigned)key * 2654435761u >> 20];
    if (g->key == key) return g;
    if (g->bm) stbtt_FreeBitmap(g->bm, 0);
    float s = stbtt_ScaleForPixelHeight(from, size); int adv, lsb;
    stbtt_GetCodepointHMetrics(from, c, &adv, &lsb);
    g->bm = stbtt_GetCodepointBitmap(from, s, s, c, &g->w, &g->h, &g->x, &g->y);
    g->adv = adv * s * 64; g->key = key; return g;
}
static int utf(const char **s) {
    int c = (unsigned char)*(*s)++, n = c >= 0xf0 ? 3 : c >= 0xe0 ? 2 : c >= 0xc0 ? 1 : 0;
    if (!n) return c;
    c &= 0x3f >> n; while (n-- && (**s & 0xc0) == 0x80) c = c << 6 | (*(*s)++ & 0x3f);
    if (look) { if (c == 0x2018 || c == 0x2019) c = '\''; else if (c == 0x201c || c == 0x201d) c = '"'; else if (c == 0x2013 || c == 0x2014) c = '-'; }      /* not in the Amiga font */
    return c;
}
static int textw(int f, int size, const char *s) { int w = 0; while (*s) w += glyph(f, size, utf(&s))->adv; return w / 64; }
static inline uint32_t mix(uint32_t a, uint32_t b, int t) {      /* t 0..256 */
    uint32_t rb = ((a & 0xff00ff) * (256 - t) + (b & 0xff00ff) * t) >> 8 & 0xff00ff;
    uint32_t g = ((a & 0xff00) * (256 - t) + (b & 0xff00) * t) >> 8 & 0xff00;
    return 0xff000000 | rb | g;
}
static int light(uint32_t c) { return ((c >> 16 & 255) * 3 + (c >> 8 & 255) * 6 + (c & 255)) / 10; }
static uint32_t ink(uint32_t col, uint32_t under) {          /* the other looks have few colours, so words are light on dark and dark on light */
    int gold = col == 0xffffd166 || col == 0xffffc04d;
    if (look == BLUE) return gold ? 0xffffaa33 : light(under) > 170 ? 0xff000022 : 0xffffffff;
    if (look == GREY) return light(under) <= 135 ? 0xffffffff : gold ? 0xff1c3f7a : 0xff000000;
    return gold ? 0xffffc830 : light(under) > 170 ? 0xff101020 : light(col) < 100 ? 0xffa9b5cb : col;
}
static uint32_t shine_at(int y) { return y < 0 ? 0xffffffff : y < 18 ? mix(0xffffffff, 0xff40e0ff, y * 14) : mix(0xff40e0ff, 0xffff50c0, y > 34 ? 256 : (y - 18) * 16); }
static void text(uint32_t *d, int dw, int dh, int f, int size, int x, int y, uint32_t col, const char *s) {
    int first = y, shine = look == DEMO && size >= 26;        /* large words change colour from line to line, as in a demo */
    if (look) { int u = x < 1 ? 0 : x > dw ? dw - 1 : x - 1, v = y + 2 < 0 ? 0 : y + 2 >= dh ? dh - 1 : y + 2; col = ink(col, d[v * dw + u]); if (light(col) < 60) shine = 0; if (has_amiga) y += 2; }
    int asc, X = x * 64; stbtt_GetFontVMetrics(look && has_amiga ? &amiga[f] : &font[f], &asc, 0, 0); y += asc * stbtt_ScaleForPixelHeight(look && has_amiga ? &amiga[f] : &font[f], px_size(size));
    while (*s) {
        Glyph *g = glyph(f, size, utf(&s));
        for (int j = 0; j < g->h; j++) for (int i = 0; i < g->w; i++) {
            int px_ = X / 64 + g->x + i, py = y + g->y + j, a = g->bm[j * g->w + i];
            if (a && px_ >= 0 && px_ < dw && py >= 0 && py < dh) d[py * dw + px_] = mix(d[py * dw + px_], shine ? shine_at(py - first) : col, a + (a >> 7));
        }
        X += g->adv;
    }
}
static void centred(int f, int size, int y, uint32_t col, const char *s) {
    while (size > 16 && textw(f, size, s) > W - 120) size -= 2;
    text(px, W, H, f, size, (W - textw(f, size, s)) / 2, y, col, s);
}
static const char *fit(int f, int size, const char *s, int width) {   /* the text, or its start and "..." */
    static char o[300]; snprintf(o, sizeof o - 4, "%s", s); int n = strlen(o); if (textw(f, size, o) <= width) return o;
    do { while (n && (o[--n] & 0xc0) == 0x80); while (n && o[n - 1] == ' ') n--; strcpy(o + n, "..."); } while (n && textw(f, size, o) > width);
    return o;
}
static void para(int size, int cx, int y, int step, int lines, int width, uint32_t col, const char *s) {   /* wrapped, centred on cx; "..." when cut */
    char line[400] = "", n[400];
    while (lines) {
        while (*s == ' ') s++;
        int w = strcspn(s, " "); snprintf(n, sizeof n, "%s%s%.*s", line, *line ? " " : "", w, s);
        if (w && (!*line || (textw(0, size, n) <= width && strlen(n) < sizeof n - 8))) { strcpy(line, n); s += w; continue; }
        if (!*line) return;
        if (w && lines == 1) { while (textw(0, size, line) > width - 24 && strrchr(line, ' ')) *strrchr(line, ' ') = 0; strcat(line, "..."); }
        text(px, W, H, 0, size, cx - textw(0, size, line) / 2, y, col, line);
        *line = 0; y += step; lines--;
        if (!w) return;
    }
}
static int cover(int x, int y, int w, int h, int r) {        /* 0..256: how much of this pixel a rounded box fills */
    if (look) return 256;
    int cx = x < r ? r - x : x >= w - r ? x - (w - r) + 1 : 0, cy = y < r ? r - y : y >= h - r ? y - (h - r) + 1 : 0; if (!cx || !cy) return 256;
    float in = r + 0.5f - SDL_sqrtf((cx - 0.5f) * (cx - 0.5f) + (cy - 0.5f) * (cy - 0.5f)); return in <= 0 ? 0 : in >= 1 ? 256 : in * 256;
}
/* A box in the other looks: their own colours, a raised edge in GREY, and a bright line around the large ones in BLUE and DEMO. */
static void frame(uint32_t *d, int dw, int x, int y, int w, int h, int wide, uint32_t upper, uint32_t lower) {
    for (int k = 0; k < wide; k++) {
        for (int i = k; i < w - k; i++) { d[(y + k) * dw + x + i] = upper; d[(y + h - 1 - k) * dw + x + i] = lower; }
        for (int j = k; j < h - k; j++) { d[(y + j) * dw + x + k] = upper; d[(y + j) * dw + x + w - 1 - k] = lower; }
    }
}
static void square(uint32_t *d, int dw, int x, int y, int w, int h, uint32_t c) {
    static const struct { uint32_t was, is[LOOKS]; } own[] = {
        { 0xff10172a, { 0, 0xff0055aa, 0xffb4b4b4, 0xff0a0a1e } }, { 0xff141b2e, { 0, 0xff0055aa, 0xffb4b4b4, 0xff0a0a1e } },     /* panels */
        { 0xff6f7c99, { 0, 0xffffffff, 0xff000000, 0xff40a0ff } }, { 0xff232c42, { 0, 0xff002266, 0xffaaaaaa, 0xff1a1a34 } },     /* the edge of a panel, a key */
        { 0xffc2410c, { 0, 0xffdd5500, 0xffaa4422, 0xffd05a10 } }, { 0xff0055aa, { 0, 0xff003377, 0xff0055aa, 0xff0055aa } } };   /* ADF and WHDLoad */
    int panel_ = c == 0xff10172a || c == 0xff141b2e;
    for (unsigned i = 0; i < sizeof own / sizeof *own; i++) if (c == own[i].was) { c = own[i].is[look]; break; }
    for (int j = 0; j < h; j++) for (int i = 0; i < w; i++) d[(y + j) * dw + x + i] = c;
    if (look == GREY && w > 14 && h > 14) frame(d, dw, x, y, w, h, 2, 0xffffffff, 0xff000000);
    else if (look != GREY && panel_) { uint32_t e = look == BLUE ? 0xffffffff : 0xff40a0ff; frame(d, dw, x, y, w, h, 3, e, e); }
}
static void box(uint32_t *d, int dw, int x, int y, int w, int h, int r, uint32_t c) {
    if (look) { square(d, dw, x, y, w, h, c); return; }
    for (int j = 0; j < h; j++) for (int i = 0; i < w; i++) { uint32_t *p = d + (y + j) * dw + x + i; int t = (j < r || j >= h - r) && (i < r || i >= w - r) ? cover(i, j, w, h, r) : 256; *p = t == 256 ? c : mix(*p, c, t); }
}
static void plain(const Game *g, uint32_t *art, int aw, int ah) {                 /* the name on a plain colour, for games without a cover */
    static const uint32_t tint[] = { 0xff2f5d8c, 0xff8c3b4a, 0xff3d7a5b, 0xff7a5a2e, 0xff5a4a8c, 0xff2e7a80 };
    unsigned h = 0; for (const char *s = g->name; *s; s++) h = h * 31 + (unsigned char)*s;
    uint32_t c = tint[h % 6]; char w[200], line[200] = ""; int size = aw > 200 ? 40 : 21, y = ah / 4;
    for (int j = 0; j < ah; j++) for (int i = 0; i < aw; i++) art[j * aw + i] = mix(c, 0xff000000, j * 130 / ah);
    snprintf(w, sizeof w, "%s", g->name);
    for (char *s = w, *t; ; s = 0) {
        t = strtok(s, " "); char n[420]; snprintf(n, sizeof n, "%s%s%s", line, *line ? " " : "", t ? t : "");
        if (!t || (*line && textw(1, size, n) > aw * 7 / 8)) {
            int z = size; while (z > 11 && textw(1, z, line) > aw * 9 / 10) z -= 2;
            if (y < ah - size - 10) text(art, aw, ah, 1, z, (aw - textw(1, z, line)) / 2, y, 0xffffffff, line);
            y += size * 23 / 20; snprintf(line, sizeof line, "%s", t ? t : "");
        } else snprintf(line, sizeof line, "%.199s", n);
        if (!t) break;
    }
}
static void shrink(const uint8_t *im, int w, int h, uint32_t *d, int dw, int tw, int th) {
    for (int j = 0; j < th; j++) for (int i = 0; i < tw; i++) {
        int x0 = (long)i * w / tw, x1 = (long)(i + 1) * w / tw, y0 = (long)j * h / th, y1 = (long)(j + 1) * h / th;
        if (x1 <= x0) x1 = x0 + 1;
        if (y1 <= y0) y1 = y0 + 1;
        unsigned r = 0, gg = 0, b = 0, c = 0;
        for (int y = y0; y < y1; y++) for (int x = x0; x < x1; x++) { const uint8_t *p = im + 3 * (y * w + x); r += p[0]; gg += p[1]; b += p[2]; c++; }
        d[j * dw + i] = 0xff000000 | r / c << 16 | gg / c << 8 | b / c;
    }
}
static void thumb(const char *file, uint32_t *d) {            /* a small picture of the game */
    int w, h, n; uint8_t *im = 0; for (int i = 0; i < TW * TH; i++) d[i] = 0xff20283a;
    if (file && stbi_info(file, &w, &h, &n) && (long)w * h < 12000000) im = stbi_load(file, &w, &h, &n, 3);
    if (im) { shrink(im, w, h, d, TW, TW, TH); stbi_image_free(im); }
}
static void show_thumb(const uint32_t *t, int x, int y, int w, int h, uint32_t edge) {
    for (int j = -3; j < h + 3; j++) for (int i = -3; i < w + 3; i++) px[(y + j) * W + x + i] = i < 0 || j < 0 || i >= w || j >= h ? edge : t[j * TH / h * TW + i * TW / w];
}
/* The game's cover, aw x ah, or its name on a plain colour. */
static void art_of(const Game *g, uint32_t *art, int aw, int ah) {
    int w, h, n; uint8_t *im = 0;
    if (g->cover && stbi_info(g->cover, &w, &h, &n) && (long)w * h < 12000000) im = stbi_load(g->cover, &w, &h, &n, 3);
    if (!im) { plain(g, art, aw, ah); return; }
    int tw = aw, th = (long)h * aw / w; if (th > ah) { th = ah; tw = (long)w * ah / h; }     /* the whole cover, and around it the same cover, blurred and dark */
    if (tw < 1) tw = 1;
    if (th < 1) th = 1;
    enum { B = 8 }; uint32_t soft[B * B]; shrink(im, w, h, soft, B, B, B);
    for (int j = 0; j < ah; j++) for (int i = 0; i < aw; i++) {
        int u = i * (B - 1) * 256 / aw, v = j * (B - 1) * 256 / ah; uint32_t *a = soft + (v >> 8) * B + (u >> 8);
        art[j * aw + i] = mix(mix(mix(a[0], a[1], u & 255), mix(a[B], a[B + 1], u & 255), v & 255), 0xff0b1020, 120);
    }
    shrink(im, w, h, art + (ah - th) / 2 * aw + (aw - tw) / 2, aw, tw, th); stbi_image_free(im);
}
static void make_tile(Game *g) {                             /* only the cover, with a small pill for the kind of game */
    g->tile = malloc(TILEW * TILEH * 4); art_of(g, g->tile, TILEW, TILEH); find_saves(g);
    const char *k = g->type == ADF ? "ADF" : "WHDLoad"; int w = textw(1, 14, k) + 14;
    box(g->tile, TILEW, 5, TILEH - 25, w, 20, 10, g->type == ADF ? 0xffc2410c : 0xff0055aa); text(g->tile, TILEW, TILEH, 1, 14, 12, TILEH - 23, 0xffffffff, k);
}
/* The card: cover on top, then a strip with a pill for the kind of game and the number of disks. */
static void picture(Game *g) {
    uint32_t *art = malloc(AW * AH * 4);
    g->pic = malloc(CW * CH * 4); find_saves(g); read_note(g); art_of(g, art, AW, AH);
    for (int j = 0; j < CH; j++) for (int i = 0; i < CW; i++) {
        int edge = 256 - (i < 2 || j < 2 || i >= CW - 2 || j >= CH - 2 ? 0 : cover(i - 2, j - 2, CW - 4, CH - 4, ROUND - 2));
        g->pic[j * CW + i] = mix(mix(0xfff4f1ea, 0xffd3cfc6, j * 256 / CH), 0xffffffff, edge);
    }
    if (look) { static const uint32_t body[LOOKS][3] = { { 0 }, { 0xffffffff, 0xffffffff, 0xffffffff }, { 0xffaaaaaa, 0xffffffff, 0xff000000 }, { 0xff14142c, 0xff5060a0, 0xff5060a0 } };
        for (int i = 0; i < CW * CH; i++) g->pic[i] = body[look][0];
        frame(g->pic, CW, 0, 0, CW, CH, 3, body[look][1], body[look][2]); }
    for (int j = 0; j < AH; j++) for (int i = 0; i < AW; i++) { uint32_t *p = g->pic + (j + AX) * CW + i + AX; *p = mix(*p, art[j * AW + i], cover(i, j, AW, AH, 10)); }
    free(art);
    const char *k = g->type == ADF ? "ADF" : "WHDLoad"; int pw = textw(1, 24, k) + 36, y = AX + AH + 13;
    box(g->pic, CW, AX, y, pw, 40, 20, g->type == ADF ? 0xffc2410c : 0xff0055aa); text(g->pic, CW, CH, 1, 24, AX + 18, y + 7, 0xffffffff, k);
    if (g->type == ADF) { char d[20]; snprintf(d, sizeof d, "%d disk%s", g->ndisks, g->ndisks > 1 ? "s" : ""); text(g->pic, CW, CH, 0, 24, CW - AX - 6 - textw(0, 24, d), y + 7, 0xff3b4356, d); }
}
/* Under a card: a soft shadow, and for the chosen one (lit 0..1) a bright edge. Along straight sides one value serves the whole side, for speed. */
enum { SOFT = 22, DOWN = 8 };
typedef struct { int dark, edge; } Shade;
static Shade shade(int i, int j, int w, int h, float r, float lit) {
    float ax = SDL_fabsf(i + 0.5f - w / 2.0f) - w / 2.0f + r, ay = SDL_fabsf(j + 0.5f - h / 2.0f) - h / 2.0f + r, by = SDL_fabsf(j + 0.5f - DOWN - h / 2.0f) - h / 2.0f + r;
    float e = (ax > 0 && ay > 0 ? SDL_sqrtf(ax * ax + ay * ay) : ax > ay ? ax : ay) - r, d = (ax > 0 && by > 0 ? SDL_sqrtf(ax * ax + by * by) : ax > by ? ax : by) - r;
    if (d < 0) d = 0;
    Shade s = { look ? d <= 0 ? 130 : 0 : d < SOFT ? 150 * (1 - d / SOFT) * (1 - d / SOFT) : 0, e < 5 ? lit * 256 * (e < 4 ? 1 : 5 - e) : 0 }; return s;
}
static int top_ = 0, end_ = H;                                 /* cards and tiles are only drawn between these lines */
static void shadow_of(int w, int h, float r, float cx, float cy, float lit) {
    if (look) r = 0;
    int x0 = cx - w / 2, y0 = cy - h / 2, ri = r + 1; Shade side[2 * SOFT + 4];
    for (int i = 0; i < SOFT + 2; i++) { side[i] = shade(i - SOFT, h / 2, w, h, r, lit); side[SOFT + 2 + i] = shade(w - 2 + i, h / 2, w, h, r, lit); }
    for (int j = -SOFT; j < h + SOFT + DOWN; j++) {
        int y = y0 + j; if (y < top_ || y >= end_) continue;
        int straight = j > ri + DOWN && j < h - ri; Shade m = shade(w / 2, j, w, h, r, lit);
        for (int i = -SOFT; i < w + SOFT; i++) {
            if (straight && i == 2) i = w - 2;                /* the card itself covers these */
            else if (i == ri + 1 && j >= 2 && j < h - 2) i = w - ri;
            int x = x0 + i; if (x < 0 || x >= W) continue;
            Shade s = straight ? side[i < 2 ? i + SOFT : i - w + SOFT + 4] : i > ri && i < w - ri ? m : shade(i, j, w, h, r, lit); uint32_t *p = &px[y * W + x];
            if (s.dark) *p = mix(*p, 0xff000000, s.dark);
            if (s.edge) *p = mix(*p, PICK, s.edge);
        }
    }
}
static void shadow(float cx, float cy, float scale, float lit) { shadow_of(CW * scale, CH * scale, ROUND * scale, cx, cy, lit); }
static void blit_of(const uint32_t *s, int sw, int sh, int round, float cx, float cy, float scale, int dark) {
    int w = sw * scale, h = sh * scale, x0 = cx - w / 2, y0 = cy - h / 2; if (w < 2 || h < 2) return;
    int stepx = (sw - 1) * 65536 / w, stepy = (sh - 1) * 65536 / h;
    int same_size = w == sw && h == sh; if (same_size) stepx = stepy = 65536;
    for (int j = 0; j < h; j++) {
        int y = y0 + j; if (y < top_ || y >= end_) continue;
        int sy = j * stepy, fy = sy >> 8 & 255; const uint32_t *a = s + (sy >> 16) * sw, *b = a + ((sy >> 16) < sh - 1 ? sw : 0);
        int corner = j < round || j >= h - round;
        int i0 = x0 < 0 ? -x0 : 0, i1 = x0 + w > W ? W - x0 : w; uint32_t *d = px + y * W + x0;
        for (int i = i0; i < i1; i++) {
            int sx = i * stepx, fx = sx >> 8 & 255, k = sx >> 16;
            uint32_t c = same_size ? a[k] : mix(mix(a[k], a[k + 1], fx), mix(b[k], b[k + 1], fx), fy);
            if (dark) c = mix(c, 0xff0b1020, dark);
            d[i] = corner && (i < round || i >= w - round) ? mix(d[i], c, cover(i, j, w, h, round)) : c;
        }
    }
}
static void blit(const uint32_t *s, float cx, float cy, float scale, int dark) { blit_of(s, CW, CH, ROUND * scale, cx, cy, scale, dark); }
static void star(int cx, int cy, int r) {                    /* the mark on a favourite */
    for (int y = -r - 9; y <= r + 9; y++) for (int x = -r - 9; x <= r + 9; x++) {
        float d = SDL_sqrtf(x * x + y * y), edge = r + 9 - d; if (edge <= 0) continue;
        if (cy + y < top_ || cy + y >= end_) continue;
        uint32_t *p = &px[(cy + y) * W + cx + x]; if (!look || r > 11) *p = mix(*p, 0xff0b1020, edge > 1 ? 225 : edge * 225);
        float a = SDL_fabsf(SDL_fmodf(SDL_atan2f(x, -y) + 6.2831853f, 1.2566371f) - 0.62831853f);      /* 0 between two points, 0.628 at a point */
        a = 0.62831853f - a; float lim = r * 0.40f * SDL_sinf(0.62831853f) / (0.40f * SDL_sinf(0.62831853f - a) + SDL_sinf(a)), in = lim - d + 0.5f;
        if (in > 0) *p = mix(*p, look == GREY && r < 12 ? 0xffc05000 : 0xffffd166, in > 1 ? 256 : in * 256);
    }
}
static int in_floppy(float x, float y) {                     /* -1..1 both ways: 0 outside, 1 the plastic, 2 the shutter and the label */
    if (x < -1 || x > 1 || y < -1 || y > 1 || x - y > 1.65f) return 0;
    return (y < -0.3f && x > -0.5f && x < 0.45f && !(x > 0.08f && x < 0.3f && y < -0.45f)) || (y > 0.1f && x > -0.68f && x < 0.68f) ? 2 : 1;
}
static void floppy(int cx, int cy, int r) {                  /* the mark on a game with something saved */
    for (int y = -r - 9; y <= r + 9; y++) for (int x = -r - 9; x <= r + 9; x++) {
        float edge = r + 9 - SDL_sqrtf(x * x + y * y); if (edge <= 0 || cy + y < top_ || cy + y >= end_) continue;
        uint32_t *p = &px[(cy + y) * W + cx + x]; if (!look || r > 11) *p = mix(*p, 0xff0b1020, edge > 1 ? 225 : edge * 225);
        if (x < -r || x > r || y < -r || y > r) continue;
        int n[3] = { 0 }; for (int k = 0; k < 16; k++) n[in_floppy((x + (k % 4 - 1.5f) / 4) / (r * 0.85f), (y + (k / 4 - 1.5f) / 4) / (r * 0.85f))]++;
        if (n[1] + n[2]) *p = mix(*p, mix(look == GREY && r < 12 ? 0xff0055aa : 0xff3fa7ff, 0xffffffff, n[2] * 256 / (n[1] + n[2])), (n[1] + n[2]) * 16);
    }
}
static void bars(int cx, int cy, int r) {                    /* the mark on the paused game */
    for (int y = -r - 9; y <= r + 9; y++) for (int x = -r - 9; x <= r + 9; x++) {
        float edge = r + 9 - SDL_sqrtf(x * x + y * y); if (edge <= 0 || cy + y < top_ || cy + y >= end_ || cx + x < 0 || cx + x >= W) continue;
        uint32_t *p = &px[(cy + y) * W + cx + x]; if (!look || r > 11) *p = mix(*p, 0xff0b1020, edge > 1 ? 225 : edge * 225);
        int a = x < 0 ? -x : x, gap = (r + 2) / 5, wide = (r * 2 + 2) / 5; if (a >= gap && a <= gap + wide && y >= -r * 3 / 4 && y <= r * 3 / 4) *p = look == GREY && r < 12 ? 0xff000000 : 0xffffffff;
    }
}
/* Buttons as they look: round for the gamepad, in the colours of the THEA1200's own, square for the keyboard. With d = 0 only the width is measured. */
static int hs = 21;                                          /* size of the words; the buttons follow */
static int button(uint32_t *d, int x, int y, const char *name, int pad) {
    int t = hs * 18 / 21, h = hs * 30 / 21, w = textw(1, t, name) + (pad ? 22 : 18) * hs / 21; if (w < h) w = h;
    if (d) {
        int c = name[1] ? 0 : *name; uint32_t face = c == 'A' ? 0xffd3202f : c == 'B' ? 0xff2460cc : c == 'X' ? 0xff168a43 : c == 'Y' ? 0xffffb51f : 0xff6a7183;      /* HOME, MENU, L and R are grey */
        box(d, W, x, y, w, h, pad ? h / 2 : 6, pad ? face : 0xffc9d2e3);
        if (!pad) box(d, W, x + 2, y + 2, w - 4, h - 5, 5, 0xff232c42);
        text(d, W, H, 1, t, x + (w - textw(1, t, name)) / 2, y + (look ? (h - px_size(t)) / 2 - 2 : 3 * hs / 21), pad && c == 'Y' ? 0xff20160a : 0xffffffff, name);
    }
    return w;
}
typedef struct { const char *pad, *key, *what; } Hint;
static int bykeys, both;                                     /* bykeys: the keyboard was used last, not the gamepad. A hint shows the button for that one; both: for the two, on the help page */
static int hint(uint32_t *d, int x, int y, const Hint *h, uint32_t col) {      /* the buttons, then what they do */
    int w = 0, near = hs < 21 ? 3 : 5, two = h->pad && h->key && !both; if (h->pad && !(two && bykeys)) w += button(d, x, y, h->pad, 1) + near;
    if (h->key && !(two && !bykeys)) w += button(d, x + w, y, h->key, 0) + near;
    if (d) text(d, W, H, 0, hs, x + w + near - 1, y + 1, col, h->what);
    return w + near - 1 + textw(0, hs, h->what);
}
static void hints(int y, const Hint *h, int n) {              /* one row, in the middle, smaller if it is long */
    int w, gap, was = hs;
    for (;; hs--) { w = 0; for (int i = 0; i < n; i++) w += hint(0, 0, 0, h + i, 0); if (w + (n - 1) * 9 <= W - 50 || hs <= 14) break; }
    gap = n > 1 ? (W - 50 - w) / (n - 1) : 0; if (gap > 44) gap = 44; if (gap < 6) gap = 6;
    int x = (W - w - gap * (n - 1)) / 2; y += (was - hs) * 5 / 7; for (int i = 0; i < n; i++) x += hint(px, x, y, h + i, 0xffe4e9f4) + gap;
    hs = was;
}
static void draw_slots(const Game *g) {
    int x0 = (W - SLOTS * TW - (SLOTS - 1) * 34) / 2, mine = paused == g, full = g->saves >> slot & 1;
    for (int i = 0; i < SLOTS; i++) {
        int x = x0 + i * (TW + 34), y = 536; char n[12]; snprintf(n, sizeof n, "%d", i + 1); show_thumb(slotpic[i], x, y, TW, TH, i == slot ? PICK : 0xff56617a);
        if (!(g->saves >> i & 1)) text(px, W, H, 0, 22, x + (TW - textw(0, 22, "Empty")) / 2, y + 38, 0xffa9b5cb, "Empty");
        box(px, W, x + 4, y + 4, 26, 26, 6, 0xff0b1020); text(px, W, H, 1, 20, x + 17 - textw(1, 20, n) / 2, y + 6, 0xffffffff, n);
    }
    if (msg_until > SDL_GetTicks()) return;
    Hint h[4]; int n = 0; h[n++] = (Hint){ 0, "Left / Right", "Choose a slot" };
    if (full) h[n++] = (Hint){ "A", "Enter", "Resume this saved game" }; else if (mine) h[n++] = (Hint){ "A", "Enter", "Save here" };
    if (full && mine) h[n++] = (Hint){ "Y", "F1", "Save over it" };
    h[n++] = (Hint){ "B", "Esc", "Back" }; hints(look ? 672 : 660, h, n);
}
static void state_of(const Game *g, char *t, int room) {     /* "Amiga 500, Kickstart 1.3, 2 disks, fast, 1 saved" */
    int saves = __builtin_popcount(g->saves); char d[20] = "", sv[60] = ""; if (g->ndisks > 1) snprintf(d, sizeof d, ", %d disks", g->ndisks);
    if (saves) snprintf(sv, sizeof sv, ", %d saved", saves);
    if (g == paused) snprintf(sv + strlen(sv), sizeof sv - strlen(sv), "%s", kept ? ", paused and saved" : ", paused, not saved yet");
    snprintf(t, room, "%s%s, %s%s%s", g->type == ADF ? machines[g->machine].label : "WHDLoad", d, speed_of(g) == FAST ? "fast" : speed_of(g) == SLOW ? "7 MHz" : "normal speed", g->set[S_TV] == 1 ? ", 50 Hz" : g->set[S_TV] == 2 ? ", 60 Hz" : "", sv);
}
static const char *tags_of(const Game *g) { const char *t = g->type == ADF ? strpbrk(g->file, "([") : 0; return t ? t : ""; }     /* collections have many versions of a game; this tells them apart */
static const char *kind_name(int k) { return k == ANY ? "All types" : k == UNKNOWN ? "Type not known" : kinds[k]; }
static const char *const tab[FILTERS] = { "All", "Favourites", "WHDLoad", "ADF" };
static void draw_top(const Game *g, int sel) {               /* what is shown, and which game is chosen */
    int x = 60 + 16; if (!panel) x += button(px, 60, 41, "L", 1);
    for (int i = 0; i < FILTERS; i++) {
        text(px, W, H, 1, 28, x, 36, i == filter ? 0xffffffff : 0xffa3b0c8, tab[i]); int w = textw(1, 28, tab[i]);
        if (i == filter) for (int y = 72; y < 76; y++) for (int k = 0; k < w; k++) px[y * W + x + k] = PICK;
        x += w + 44;
    }
    if (!panel) x += button(px, x - 28, 41, "R", 1);
    if (*query || kind != ANY) { char both[200]; snprintf(both, sizeof both, "%s%s%s%s%s", *query ? "\"" : "", query, *query ? "\"" : "", *query && kind != ANY ? ", " : "", kind != ANY ? kind_name(kind) : ""); const char *k = fit(1, 22, both, 370); box(px, W, x - 8, 38, textw(1, 22, k) + 32, 36, 18, PICK); text(px, W, H, 1, 22, x + 8, 43, 0xffffffff, k); }
    if (!g) return;
    char n[60], t[160]; snprintf(n, sizeof n, "%d of %d", sel + 1, ngames); text(px, W, H, 0, 26, W - 60 - textw(0, 26, n), look ? 24 : 40, 0xffb9c4d8, n);
    state_of(g, t, sizeof t); text(px, W, H, 0, 20, W - 60 - textw(0, 20, t), look ? 51 : panel ? 74 : 80, 0xffa9b5cb, t);
}
/* The panel at the right about the chosen game: its cover, up to two screenshots, and the text. A view that has it leaves the screen free from x = 800. */
enum { SHOTW = 206, SHOTH = 155, BIGW = 392, BIGH = 294 };
static struct { const Game *g; int big, n; uint32_t pic[2][BIGW * BIGH]; } shots;      /* only those of the chosen game are kept; n: how many are ready; big: one large one, for the carousel, which shows the cover itself */
static int load_shot(Game *g) {                              /* one at a time. 0: there is nothing left to do */
    int big = view == ROW, W_ = big ? BIGW : SHOTW, H_ = big ? BIGH : SHOTH; if (shots.g != g || shots.big != big) { shots.g = g; shots.big = big; shots.n = 0; }
    if (shots.n == (big ? 1 : 2) || !g->shot[shots.n]) return 0;
    static int told_; uint32_t t = SDL_GetTicks(), *d = shots.pic[shots.n]; int w, h, n; uint8_t *im = 0; char **f = &g->shot[shots.n];
    if (stbi_info(*f, &w, &h, &n) && (long)w * h < 12000000) im = stbi_load(*f, &w, &h, &n, 3);
    if (!im) { lg("not a picture: %s", *f); free(*f); f[0] = shots.n ? 0 : g->shot[1]; g->shot[1] = 0; return 1; }
    int tw = W_, th = H_; if (w * 10 < h * 11) tw = (long)w * th / h; else if (w * 10 > h * 18) th = (long)h * tw / w;      /* the Amiga's own shapes fill a 4:3 screen, others keep theirs */
    if (tw < 1) tw = 1;
    if (th < 1) th = 1;
    for (int i = 0; i < W_ * H_; i++) d[i] = 0xff000000;
    shrink(im, w, h, d + (H_ - th) / 2 * W_ + (W_ - tw) / 2, W_, tw, th); stbi_image_free(im); shots.n++;
    if (told_ < 5) { told_++; lg("a screenshot of %d x %d took %u ms", w, h, SDL_GetTicks() - t); }
    return 1;
}
static void draw_details(const Game *g) {
    int c = 1022, y = 124, left = c - 196, two = !!g->shot[1]; box(px, W, c - 210, LISTTOP - 8, 420, LINES * LINEH + 16, 14, 0xff10172a);
    if (view == ROW) {
        if (g->shot[0]) {
            if (shots.g == g && shots.big && shots.n) blit_of(shots.pic[0], BIGW, BIGH, 8, c, y + BIGH / 2, 1, 0); else box(px, W, left, y, BIGW, BIGH, 8, 0xff20283a);
            y += BIGH + 12;
        }
        two = 0;
    } else {
        float z = g->shot[0] ? 0.54f : 0.7f; int w = CW * z, h = CH * z, x = g->shot[0] ? left + w / 2 : c;
        shadow(x, y + h / 2, z, 0); if (g->pic) blit(g->pic, x, y + h / 2, z, 0); else box(px, W, x - w / 2, y, w, h, ROUND * z, 0xff20283a);
        for (int i = 0; i < 2 && g->shot[i]; i++) {
            int sy = two ? y + i * (SHOTH + 8) : y + (h - SHOTH) / 2, sx = c + 196 - SHOTW;
            if (shots.g == g && !shots.big && i < shots.n) blit_of(shots.pic[i], SHOTW, SHOTH, 8, sx + SHOTW / 2, sy + SHOTH / 2, 1, 0); else box(px, W, sx, sy, SHOTW, SHOTH, 8, 0xff20283a);
        }
        if (two) { if (g->info) para(17, x, y + h + 10, 22, 3, w, 0xffffd166, g->info); y += 2 * SHOTH + 22; } else y += h + 14;
    }
    const char *v = fit(0, 18, tags_of(g), 384);
    if (*v) { text(px, W, H, 0, 18, c - textw(0, 18, v) / 2, y, 0xffa3b0c8, v); y += 24; }
    if (!two && g->info && *g->info) { para(20, c, y, 25, 2, 384, 0xffffd166, g->info); y += textw(0, 20, g->info) > 384 ? 54 : 29; }
    if (g->about) para(19, c, y, 24, (630 - y) / 24, 384, 0xffd5dcea, g->about);
    else if (view == ROW && !g->shot[0] && !g->info) para(19, c, 330, 26, 4, 340, 0xffa9b5cb, "No screenshots or description. Amiga Game Manager Companion can get them for you.");
}
static void draw_row(const Game *g, float pos) {             /* cards in a row: the view called carousel */
    for (int k = 4; k >= 0; k--) for (int side = -1; side <= 1; side += 2) {   /* far ones first */
        int c = (int)SDL_floorf(pos + 0.5f), i = c + side * k; if ((!k && side > 0) || i < 0 || i >= ngames || !games[i]->pic) continue;
        float d = i - pos, a = SDL_fabsf(d), near = a < 1 ? a : 1;
        float x = panel ? W / 2 + (d < 0 ? -1 : 1) * (near * 300 + (a > 1 ? (a - 1) * 215 : 0)) : 420 + (d < 0 ? -1 : 1) * (near * 258 + (a > 1 ? (a - 1) * 240 : 0)), y = panel ? 280 : 332, z = (1 - near * 0.4f) * (panel ? 0.88f : 1);
        if (x < -200 || x > (panel ? W + 200 : 1100)) continue;      /* the next but one goes behind the panel */
        shadow(x, y, z, 1 - near); blit(games[i]->pic, x, y, z, near * 70 + (a > 1 ? (a - 1) * 35 : 0));
        if (games[i] == paused) bars(x, y - 194 * z, 26 * z);      /* also beside the chosen one, so that it can be found */
    }
    if (!panel) {
        if (g->fav) star(420 + 146, 332 - 194, 26);
        if (g->saves) floppy(420 - 146, 332 - 194, 26);
        draw_details(g); const char *n = fit(1, 38, g->name, 716); text(px, W, H, 1, 38, 420 - textw(1, 38, n) / 2, 570, 0xffffffff, n); return;
    }
    char v[64]; snprintf(v, sizeof v, "%.60s", tags_of(g)); text(px, W, H, 0, 18, W - 60 - textw(0, 18, v), look ? 74 : 100, 0xffa3b0c8, v);
    if (g->fav) star(W / 2 + 128, 112, 26);
    if (g->saves) floppy(W / 2 - 128, 112, 26);
    centred(1, 38, 482, 0xffffffff, g->name);
    if (paused) {
        int low = look ? 28 : 0; if (look) { box(px, W, 50, 109, 428, 90, 0, 0xff6f7c99); box(px, W, 52, 111, 424, 86, 0, 0xff141b2e); }
        show_thumb(pausedpic, 63, 90 + low, 96, 72, PICK); char v[60], *q = v; snprintf(v, sizeof v, "%.50s", paused->name);
        while (textw(1, 20, v) > 290 && strrchr(v, ' ')) *strrchr(v, ' ') = 0;
        text(px, W, H, 0, 18, 176, 88 + low, 0xffffd166, kept ? "Paused, and saved" : "Paused, not saved yet"); text(px, W, H, 1, 20, 176, 110 + low, 0xffffffff, q); { static const Hint h = { "HOME", "F6", "Resume" }; hint(px, 176, 135 + low, &h, 0xffe4e9f4); }
    }
    draw_slots(g);
}
static int first_tile(int sel) {                             /* the top row of tiles that keeps the chosen one in the middle */
    int rows = (ngames + COLS - 1) / COLS, t = sel / COLS - 1; if (t > rows - TILEROWS) t = rows - TILEROWS; return t < 0 ? 0 : t;
}
static void draw_tiles(const Game *g, float top, int sel) {
    top_ = TILETOP - 12; end_ = TILETOP + TILEROWS * PITCHY - 6;
    for (int last = 0; last < 2; last++) for (int i = (int)top * COLS; i < ngames && i < ((int)top + TILEROWS + 1) * COLS; i++) {
        if ((i == sel) != last) continue;                    /* the chosen one on top */
        const Game *t = games[i]; float x = 62 + i % COLS * PITCHX + TILEW / 2, y = TILETOP + (i / COLS - top) * PITCHY + TILEH / 2, z = last ? 1.1f : 1;
        shadow_of(TILEW * z, TILEH * z, 10, x, y, last);
        if (t->tile) blit_of(t->tile, TILEW, TILEH, 10, x, y, z, last ? 0 : 40);
        else for (int j = 0; j < TILEH; j++) for (int k = 0, Y = y - TILEH / 2 + j; k < TILEW && Y >= top_ && Y < end_; k++) { uint32_t *p = &px[Y * W + (int)x - TILEW / 2 + k]; *p = mix(*p, 0xff20283a, cover(k, j, TILEW, TILEH, 10)); }
        if (t->fav) star(x + TILEW / 2 - 16, y - TILEH / 2 + 16, 13);
        if (t->saves) floppy(x - TILEW / 2 + 16, y - TILEH / 2 + 16, 13);
        if (t == paused) bars(x, y - TILEH / 2 + 16, 13);
    }
    top_ = 0; end_ = H; draw_details(g);
    const char *v = fit(1, 30, g->name, 716); text(px, W, H, 1, 30, 420 - textw(1, 30, v) / 2, 598, 0xffffffff, v);
}
static void draw_list(const Game *g, int sel) {
    int first = sel - LINES / 2, x = 60, w = 720; if (first > ngames - LINES) first = ngames - LINES; if (first < 0) first = 0;
    int rows = ngames < LINES ? ngames : LINES; box(px, W, x - 12, LISTTOP - 8, w + 24, rows * LINEH + 16, 14, 0xff10172a);
    for (int i = first; i < first + rows; i++) {
        const Game *t = games[i]; int y = LISTTOP + (i - first) * LINEH, on = i == sel; const char *k = t->type == ADF ? "ADF" : "WHDLoad"; char types[200] = "";
        if (on) box(px, W, x - 4, y, w + 8, LINEH, 10, PICK);
        for (int b = 0; b < nkinds; b++) if (t->kinds >> b & 1 && strlen(types) + strlen(kinds[b]) < sizeof types - 3) { if (*types) strcat(types, ", "); strcat(types, kinds[b]); }
        text(px, W, H, on, 23, x + 34, y + 6, on ? 0xffffffff : 0xffe4e9f4, fit(on, 23, t->name, t == paused ? 300 : 340));
        text(px, W, H, 0, 18, x + 420, y + 10, on ? 0xffffe6d8 : 0xffa9b5cb, fit(0, 18, types, 196));
        int pw = textw(1, 15, k) + 20; uint32_t c = t->type == ADF ? 0xffc2410c : 0xff0055aa;      /* white on the chosen line, which is as orange as ADF */
        box(px, W, x + w - 8 - pw, y + 8, pw, 23, 11, on ? 0xffffffff : c); text(px, W, H, 1, 15, x + w + 2 - pw, y + 10, on ? c : 0xffffffff, k);
        if (t->fav) star(x + 17, y + LINEH / 2, 9);
        if (t->saves) floppy(x + 396, y + LINEH / 2, 10);
        if (t == paused) bars(x + 358, y + LINEH / 2, 10);
    }
    if (ngames > LINES) {                                    /* where this is in the whole list */
        int all_ = LINES * LINEH, h = all_ * LINES / ngames; if (h < 24) h = 24;
        box(px, W, x + w + 17, LISTTOP, 6, all_, 3, 0xff2a3550); box(px, W, x + w + 17, LISTTOP + (all_ - h) * first / (ngames - LINES), 6, h, 3, PICK);
    }
    draw_details(g);
}
static void draw(float pos, float top, int sel) {
    const Game *g = ngames ? games[sel] : 0; memcpy(px, back, W * H * 4); draw_top(g, sel);
    if (!g) {
        static const char *const why[] = { "Put games on the USB stick: .lha in the folder WHDLoad, .adf in the folder ADF.", "Choose a game and press Y or F1 to add it here.",
            "Put WHDLoad .lha files in the folder WHDLoad on the USB stick.", "Put .adf files, or .zip files with one inside, in the folder ADF on the USB stick." };
        int none = kind != ANY && count(filter, ANY);        /* only because of the type */
        const char *what = *query ? "Press X or F2 to search for something else or to stop searching." : none ? "Press MENU or Esc and choose Type of game to pick another type." : why[filter]; int w = textw(0, 26, what) + 80; box(px, W, (W - w) / 2, 246, w, 150, 18, 0xff10172a);
        centred(1, 40, 270, 0xffffffff, *query ? "Nothing here for this search" : none ? "No games of this type here" : filter == FAVOURITES ? "No favourites yet" : "No games found"); centred(0, 26, 335, 0xffb9c4d8, what);
    } else if (view == ROW || panel) draw_row(g, pos);
    else if (view == TILES) draw_tiles(g, top, sel);
    else draw_list(g, sel);
    if (panel) { if (msg_until > SDL_GetTicks()) centred(0, 24, look ? 672 : 660, 0xffffd166, msg); return; }
    if (page) return;                                        /* that has its own row */
    Hint h[7]; int n = 0;                                    /* only what is needed often: the rest is in the menu and on the help page */
    char go[80]; if (paused) { snprintf(go, sizeof go, "Resume %.60s", paused->name); snprintf(go, sizeof go, "%s", fit(0, hs, go, 230)); h[n++] = (Hint){ "HOME", "F6", go }; }      /* by name, because its mark can be off the screen */
    if (g) { h[n++] = (Hint){ "A", "Enter", "Play" }; h[n++] = (Hint){ "Hold A", "Hold Enter", "Settings" }; h[n++] = (Hint){ "B", "F7", "Saved games" }; h[n++] = (Hint){ "Y", "F1", "Favourite" }; }
    h[n++] = (Hint){ "X", "F2", "Search" }; h[n++] = (Hint){ "MENU", "Esc", "Menu" };
    if (msg_until > SDL_GetTicks()) centred(0, 22, 638, 0xffffd166, msg);
    hints(673, h, n);
}
/* ---------- the menu and the help page ---------- */
enum { M_RESUME, M_SETTINGS, M_LAYOUT, M_TYPE, M_THEME, M_HELP, M_WORKBENCH, M_LEAVE, M_ALL };
static int menuat, inmenu;                                   /* page: 0 the games, 1 the menu, 2 help, 3 the types of games, 4 the themes, 5 the search, 6 the settings of a game. inmenu: the page was opened from the menu, so Back goes there */
static int menu_items(int *item, const Game *g) {
    int n = 0; for (int i = 0; i < M_ALL; i++) if (i == M_RESUME ? !!paused : i == M_SETTINGS ? !!g : 1) item[n++] = i;
    return n;
}
static int menu_changes(int i) { return i == M_LAYOUT; }      /* this changes in the menu itself, with left and right */
static void panel_box(int x, int y, int w, int h) {
    for (int i = 0; i < W * H; i++) px[i] = mix(px[i], 0xff05070f, 150);
    box(px, W, x - 2, y - 2, w + 4, h + 4, 20, 0xff6f7c99); box(px, W, x, y, w, h, 18, 0xff141b2e);
}
static const char *const theme_name[THEMES + LOOKS - 1] = { "Dusk", "Grid", "Copper bars", "Plasma", "Floppy disks", "Blue", "Grey", "Demo" };
static int theme_was;                                        /* the theme to go back to when the list is left without choosing */
static int theme_now(void) { return look ? THEMES + look - 1 : theme; }
static const char *const vname[VIEWS] = { "Carousel", "Tiles", "List" };
static void draw_menu(const Game *g) {
    static const char *const label[M_ALL] = { "Resume the paused game", "Settings for this game", "Layout", "Type of game", "Theme", "Help", "Go to the THEA1200's Workbench", "Leave Amiga Game Manager" };
    int item[M_ALL], n = menu_items(item, g), x = 270, w = W - 2 * x, heads = g ? 3 : 2, h = 84 + n * 44 + heads * 40, y = (H - h) / 2 - 18, at = y + 68, on = item[menuat];
    panel_box(x, y, w, h); text(px, W, H, 1, 34, x + 36, y + 14, 0xffffffff, "Menu"); { const char *v = "Amiga Game Manager " VERSION; text(px, W, H, 0, 20, x + w - 36 - textw(0, 20, v), y + 24, 0xffa9b5cb, v); }
    for (int i = 0; i < n; i++) {
        int k = item[i], me = k == on; char t[200] = "", v[80];
        if (k == M_SETTINGS) snprintf(t, sizeof t, "This game: %s", g->name); else if (k == M_LAYOUT) strcpy(t, "The list of games"); else if (k == M_THEME) strcpy(t, "Amiga Game Manager");
        if (*t) { text(px, W, H, 1, 20, x + 36, at + 11, 0xffffc04d, fit(1, 20, t, w - 72)); at += 40; }
        const char *now = k == M_SETTINGS ? has_settings(g) ? "Changed" : "" : k == M_LAYOUT ? vname[view] : k == M_TYPE ? kind_name(kind) : k == M_THEME ? theme_name[theme_now()] : "";
        snprintf(v, sizeof v, me && menu_changes(k) ? "<  %s  >" : "%s", now);
        if (me) box(px, W, x + 16, at, w - 32, 42, 10, PICK);
        text(px, W, H, me, 24, x + 36, at + 5, 0xffffffff, label[k]); text(px, W, H, me, 24, x + w - 36 - textw(me, 24, v), at + 5, me ? 0xffffffff : 0xffa9b5cb, v);
        at += 44;
    }
    Hint keys[4]; int m = 0; keys[m++] = (Hint){ 0, "Up / Down", "Choose" };
    if (menu_changes(on)) keys[m++] = (Hint){ 0, "Left / Right", "Change" }; else keys[m++] = (Hint){ "A", "Enter", "OK" };
    keys[m++] = (Hint){ "B", "Esc", "Back" }; if (msg_until > SDL_GetTicks()) centred(0, 24, 672, 0xffffd166, msg); else hints(672, keys, m);
}
/* The settings of the chosen game: three tabs, because one page would be too full */
enum { TABS = 3 };
static const char *const set_tab[TABS] = { "Game", "Controls", "Screen" }; static const int tab_at[TABS + 1] = { S_SPEED, S_PAD, S_TV, S_ALL };
static const char *const on_off_name[] = { "Automatic", "On", "Off" }, *const pad_name[] = { "Automatic", "Joystick", "CD32 gamepad" }, *const fire_name[] = { "Off", "While you hold fire", "All the time" }, *const port_name[] = { "Automatic", "Mouse", "Second gamepad" },
    *const tv_name[] = { "Automatic", "50 Hz, as in Europe", "60 Hz, as in America" }, *const whole_name[] = { "Without empty edges", "Whole picture" }, *const pixel_name[] = { "Smooth", "Sharp" }, *const line_name[] = { "Off", "On" };
static const struct { const char *label; const char *const *name; const char *tip; } set_text[S_ALL] = {
    { "Speed", 0, 0 },
    { "Amiga model", 0, "Try another Amiga if the game doesn't start. Games from before 1991 were made for the Amiga 500." },
    { "Exact timing", on_off_name, "For demos and games that flicker or go wrong. It needs much more power, so a game can get too slow." },
    { "Faster graphics chip", on_off_name, "Can make a slow game quicker. Choose Off if the picture gets spoiled." },
    { "Gamepad type", pad_name, "CD32 gamepad gives games that know it all the buttons. Joystick is for games that act up with it." },
    { "Autofire", fire_name, "Fires again and again. \"All the time\" starts once you have pressed fire in the game." },
    { "Second port", port_name, "Second gamepad is for two players, Mouse is for games that need one." },
    { "B button", button_key, "Press left or right to give this button a key, or Up to jump with it." }, { "X button", button_key, "Press left or right to give this button a key, or Up to jump with it." },
    { "Y button", button_key, "Press left or right to give this button a key, or Up to jump with it." }, { "L button", button_key, "Press left or right to give this button a key, or Up to jump with it." }, { "R button", button_key, "Press left or right to give this button a key, or Up to jump with it." },
    { "TV standard", tv_name, "Try 60 Hz if the game is slow and leaves the bottom of the screen empty. The music gets faster too. Not every game follows this." },
    { "Picture", whole_name, "Choose Whole picture if part of the game is missing or the picture jumps." },
    { "Pixels", pixel_name, "Sharp shows the square pixels. Smooth softens them." },
    { "Scanlines", line_name, "Dark lines across the picture, like on an old TV." } };
static int setat, settab; static Game *unsaved; static uint32_t unsavedat;      /* the marked line and the tab; the game with changes that are not on the stick yet, and since when */
static int set_shows(int i, const Game *g) { return i != S_MODEL || g->type == ADF; }      /* WHDLoad games always run on an A1200 */
static int set_count(int i) { int n = 0; while (setting[i].val[n]) n++; return n; }
static int set_changed(int i, const Game *g) { return i == S_SPEED ? g->speed : i == S_MODEL ? g->mine : g->set[i]; }
static const char *set_value(int i, const Game *g) {
    int v = g->set[i]; if (i == S_SPEED) { int s = speed_of(g); return s == FAST ? "Fast" : s == SLOW ? "7 MHz, like an A500" : "Normal"; }
    if (i == S_MODEL) return machines[g->machine].label;
    if (i < S_KB || i > S_KR) return set_text[i].name[v];
    return !v ? "Automatic" : v == 1 ? "Up, to jump" : v == 4 ? "Esc" : v == 24 ? "Ctrl" : button_key[v];
}
static void open_settings(int from) { page = 6; inmenu = from; setat = settab = 0; msg_until = 0; }
/* Changes go to the stick when the player stops for a moment, not at every step through a long row of keys. */
static void keep_settings(void) { if (unsaved && !save_settings(unsaved)) tell("The settings could not be saved on the stick"); unsaved = 0; }
static void change_setting(Game *g, int i, int back_) {
    if (i == S_SPEED) { static const int row[] = { FAST, NORMAL, SLOW }; int n = slow_can(g) ? 3 : 2, k = 0; while (row[k] != speed_of(g)) k++; int to = row[(k + (back_ ? n - 1 : 1)) % n]; g->speed = AUTO; if (speed_of(g) != to) g->speed = to; }
    else if (i == S_MODEL) { g->machine = (g->machine + (back_ ? MACHINES - 1 : 1)) % MACHINES; g->sure = g->mine = 1; }
    else { int n = set_count(i); g->set[i] = (g->set[i] + (back_ ? n - 1 : 1)) % n; }
    unsaved = g; unsavedat = SDL_GetTicks();
}
static void normal_settings(Game *g) {
    g->speed = AUTO; g->machine = g->home; g->sure = g->homesure; g->mine = 0; memset(g->set, 0, sizeof g->set);
    unsaved = g; unsavedat = SDL_GetTicks(); tell("This game has its normal settings again");
}
static void draw_settings(const Game *g) {
    int x = 230, w = W - 2 * x, h = 590, y = 36, at = y + 130; panel_box(x, y, w, h);
    const char *t = "Settings for this game"; int tw = textw(0, 20, t); text(px, W, H, 0, 20, x + w - 36 - tw, y + 24, 0xffa9b5cb, t); text(px, W, H, 1, 32, x + 36, y + 14, 0xffffffff, fit(1, 32, g->name, w - 100 - tw));
    int X = x + 36; X += button(px, X, y + 73, bykeys ? "Tab" : "L", !bykeys) + 18;
    for (int i = 0; i < TABS; i++) {
        int on = i == settab, n = textw(1, 24, set_tab[i]), dot_ = 0; for (int k = tab_at[i]; k < tab_at[i + 1]; k++) if (set_shows(k, g) && set_changed(k, g)) dot_ = 1;
        text(px, W, H, 1, 24, X, y + 70, on ? 0xffffffff : 0xffa3b0c8, set_tab[i]); if (on) for (int j = 0; j < 4; j++) for (int k = 0; k < n; k++) px[(y + 104 + j) * W + X + k] = PICK;
        if (dot_) box(px, W, X + n + 7, y + 82, 9, 9, 4, 0xffffd166);      /* something in here was changed */
        X += n + 40;
    }
    if (!bykeys) button(px, X - 14, y + 73, "R", 1);
    for (int i = tab_at[settab]; i < tab_at[settab + 1]; i++) {
        if (!set_shows(i, g)) continue;
        int me = i == setat; char v[80]; snprintf(v, sizeof v, me ? "<  %s  >" : "%s", set_value(i, g)); if (me) box(px, W, x + 16, at, w - 32, 42, 10, PICK);
        text(px, W, H, me, 24, x + 36, at + 5, 0xffffffff, set_text[i].label); text(px, W, H, me, 24, x + w - 36 - textw(me, 24, v), at + 5, me ? 0xffffffff : set_changed(i, g) ? 0xffffd166 : 0xffa9b5cb, v); at += 43;
    }
    for (int k = 0; k < w - 72; k++) px[(y + h - 96) * W + x + 36 + k] = 0xff33405e;
    const char *tip = setat ? set_text[setat].tip : g->type == ADF ? "Fast makes the disk drives quicker and silent. Try Normal if the game doesn't load." : speed_of(g) == SLOW ? "For old games that go wrong on a faster Amiga. If a game doesn't start, choose another speed." : "Fast gives the game all the speed the THEA1200 has. Try Normal if it stutters or runs too fast.";
    para(21, W / 2, y + h - 82, 30, 2, w - 72, 0xffd5dcea, tip);
    Hint keys[5]; int m = 0; keys[m++] = (Hint){ 0, "Up / Down", "Choose" }; keys[m++] = (Hint){ 0, "Left / Right", "Change" }; keys[m++] = (Hint){ "L / R", "Tab", "Next page" };
    if (has_settings(g)) keys[m++] = (Hint){ "Y", "F1", "Back to normal" };
    keys[m++] = (Hint){ "B", "Esc", "Back" }; if (msg_until > SDL_GetTicks()) centred(0, 24, 672, 0xffffd166, msg); else hints(672, keys, m);
}
/* The list stands at the left and the rest of the screen stays as bright as it is, to show the chosen theme. */
static void draw_themes(void) {
    int n = THEMES + LOOKS - 1, x = 56, y = 116, w = 400, h = 84 + n * 54; box(px, W, x - 2, y - 2, w + 4, h + 4, 20, 0xff6f7c99); box(px, W, x, y, w, h, 18, 0xff141b2e);
    text(px, W, H, 1, 30, x + 32, y + 18, 0xffffffff, "Themes");
    for (int i = 0; i < n; i++) {
        int at = y + 68 + i * 54, on = i == theme_now(); if (on) box(px, W, x + 14, at, w - 28, 48, 12, PICK);
        text(px, W, H, on, 24, x + 32, at + 9, on ? 0xffffffff : 0xffd5dcea, theme_name[i]);
        if (i == theme_was) text(px, W, H, 0, 19, x + w - 32 - textw(0, 19, "now"), at + 12, on ? 0xffffe6d8 : 0xffa9b5cb, "now");
    }
    static const Hint keys[] = { { 0, "Up / Down", "Choose" }, { "A", "Enter", "OK" }, { "B", "Esc", "Back" } }; hints(675, keys, 3);
}
#define HEAD(X, Y, T) text(px, W, H, 1, 26, X, Y, 0xffffc04d, T)
/* The types of games, in one to three columns or more */
static int fat, korder[KINDS + 2], nk, kper;                 /* fat: the marked one. korder: all types, the types by name, not known; kper: how many in a column */
static int kcmp(const void *a, const void *b) { return strcasecmp(kinds[*(int *)a], kinds[*(int *)b]); }
static void open_types(void) {
    nk = 0; korder[nk++] = ANY; for (int i = 0; i < nkinds; i++) korder[nk++] = i;
    qsort(korder + 1, nkinds, sizeof *korder, kcmp); if (nkinds && count(ALL, UNKNOWN)) korder[nk++] = UNKNOWN;
    kper = nk <= 42 ? 14 : (nk + 2) / 3; page = 3; fat = 0; for (int i = 0; i < nk; i++) if (korder[i] == kind) fat = i;
}
static void types_move(int act) {
    if (act == 'U') fat = (fat + nk - 1) % nk;
    if (act == 'D') fat = (fat + 1) % nk;
    if (act == 'l' && fat >= kper) fat -= kper;
    if (act == 'r' && fat / kper < (nk - 1) / kper) fat = fat + kper < nk ? fat + kper : nk - 1;
}
static void draw_types(void) {
    int step = 532 / kper, z = step > 30 ? 22 : step * 2 / 3, wide = 380; char t[80]; panel_box(40, 24, W - 80, 632);
    if (filter == ALL) strcpy(t, "Type of game"); else snprintf(t, sizeof t, "Type of game, in %s", tab[filter]);
    HEAD(76, 42, t);
    for (int i = 0; i < nk; i++) {
        int k = korder[i], X = 64 + i / kper * (wide + 6), y = 92 + i % kper * step, at = i == fat, now = k == kind, n = count(filter, k); char num[12]; snprintf(num, sizeof num, "%d", n);
        if (at) box(px, W, X, y, wide, step - 2, 10, PICK);
        if (now) box(px, W, X + 10, y + step / 2 - 6, 10, 10, 5, at ? 0xffffffff : 0xffffc04d);
        text(px, W, H, now, z, X + 30, y + (step - z * 4 / 3) / 2 + 2, now || at ? 0xffffffff : n ? 0xffe4e9f4 : 0xff7f8ba3, fit(now, z, kind_name(k), wide - 50 - textw(0, z, num)));
        text(px, W, H, 0, z * 9 / 10, X + wide - 12 - textw(0, z * 9 / 10, num), y + (step - z * 6 / 5) / 2 + 2, at ? 0xffffe6d8 : 0xffa9b5cb, num);
    }
    if (!nkinds) para(20, 760, 190, 28, 4, 560, 0xffa9b5cb, "The types come with the covers and descriptions. Run \"Get covers and details.bat\" on the stick in a Windows PC, and they show up here.");
    static const Hint keys[] = { { 0, "Arrows", "Choose" }, { "A", "Enter", "OK" }, { "B", "Esc", "Back" } }; hints(674, keys, 3);
}
/* The search: letters to choose with the gamepad, or just type. The games that fit show at once on the right. */
enum { SCOLS = 6, SROWS = 6, SWIDE = 4, S_SPACE = 0, S_DELETE, S_CLEAR, S_SHOW };      /* under the letters is a row of wide keys */
static int scol, srow, typed;                                /* typed: the last key came from the keyboard, so no letter is marked and Enter shows the games */
static int inlist, lat;                                      /* inlist: choosing in the list of games that fit; lat: which one */
static void ask_changed(void) { ask[asklen] = 0; inlist = lat = 0; msg_until = 0; look_for(ask); }
static void ask_add(int c) { if (asklen < ASK - 1 && (c != ' ' || (asklen && ask[asklen - 1] != ' '))) { ask[asklen++] = c; ask_changed(); } }
static void ask_delete(void) { if (asklen) { asklen--; ask_changed(); } }
static void open_search(void) { page = 5; scol = srow = typed = 0; strcpy(ask, query); asklen = strlen(ask); ask_changed(); }
static void search_move(int act) {
    int n = srow == SROWS ? SWIDE : SCOLS, was = srow;
    if (inlist) {                                            /* left goes back to the letters */
        if (act == 'l') inlist = 0;
        if (act == 'U' && lat) lat--;
        if (act == 'D' && lat < nfound - 1) lat++;
        return;
    }
    if (nfound && (typed ? act == 'r' || act == 'D' : act == 'r' && scol == n - 1)) { inlist = 1; typed = 0; return; }
    if (typed) { typed = 0; return; }                        /* the first press only brings the mark back */
    if (act == 'l') scol = (scol + n - 1) % n;
    if (act == 'r') scol = (scol + 1) % n;
    if (act == 'U') srow = (srow + SROWS) % (SROWS + 1);
    if (act == 'D') srow = (srow + 1) % (SROWS + 1);
    if (srow == SROWS && was != SROWS) scol = scol * SWIDE / SCOLS; else if (srow != SROWS && was == SROWS) scol = (scol * SCOLS + SWIDE - 1) / SWIDE;
}
static int search_press(void) {                              /* the marked key. 1: show the games */
    if (srow < SROWS) ask_add("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"[srow * SCOLS + scol]);
    else if (scol == S_SPACE) ask_add(' ');
    else if (scol == S_DELETE) ask_delete();
    else if (scol == S_CLEAR) { asklen = 0; ask_changed(); }
    return srow == SROWS && scol == S_SHOW;
}
static void draw_search(void) {
    static const char *const wide[SWIDE] = { "Space", "Delete", "Clear", "Show" }; const int x = 76, y = 170, r = 660, rw = 544; char t[60];
    memcpy(px, back, W * H * 4); panel_box(40, 24, W - 80, 632); HEAD(x, 38, "Search for a game");
    box(px, W, x, 88, r + rw - x, 56, 10, 0xff232c42); text(px, W, H, 1, 30, x + 18, look ? 96 : 95, 0xffffffff, ask);
    { int c = x + 20 + textw(1, 30, ask); for (int j = 98; j < 134; j++) for (int i = 0; i < 3; i++) px[j * W + c + i] = PICK; }
    for (int row = 0; row <= SROWS; row++) for (int c = 0; c < (row == SROWS ? SWIDE : SCOLS); c++) {
        int w = row == SROWS ? 132 : 88, X = x + c * w, Y = y + row * 62 + (row == SROWS ? 10 : 0), on = !typed && !inlist && row == srow && c == scol; char one[2] = { "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"[row < SROWS ? row * SCOLS + c : 0], 0 };
        const char *k = row == SROWS ? wide[c] : one; int z = row == SROWS ? 23 : 28;
        box(px, W, X, Y, w - 6, 56, 10, on ? PICK : 0xff232c42); text(px, W, H, 1, z, X + (w - 6 - textw(1, z, k)) / 2, Y + (look ? (56 - px_size(z)) / 2 - 2 : (56 - z * 4 / 3) / 2), 0xffffffff, k);
    }
    if (!asklen) {
        static const char *const how[] = { "Type a part of the name.", "Spaces and capitals don't matter.", "With more words, a game must have them all.", "All games on the stick are searched." };
        for (int i = 0; i < 4; i++) text(px, W, H, 0, 22, r, y + 6 + i * 36, 0xffd5dcea, how[i]);
    } else {
        if (nfound) snprintf(t, sizeof t, "%d game%s", nfound, nfound == 1 ? "" : "s"); else strcpy(t, "No games with this name");
        text(px, W, H, 1, 24, r, y, 0xffffc04d, t);
        if (nfound && !inlist) { const char *how = typed ? "Down: choose one" : "Go right to choose one"; text(px, W, H, 0, 20, r + rw - textw(0, 20, how), y + 3, 0xffa9b5cb, how); }
        enum { ROWS = 11 }; int first = inlist ? lat - ROWS / 2 : 0; if (first > nfound - ROWS) first = nfound - ROWS; if (first < 0) first = 0;
        for (int i = first; i < nfound && i < first + ROWS; i++) {
            const Game *g = found[i]; int Y = y + 40 + (i - first) * 37, here_ = inlist && i == lat; uint32_t c = g->type == ADF ? 0xffc2410c : 0xff0055aa; const char *k = g->type == ADF ? "ADF" : "WHDLoad"; int pw = textw(1, 15, k) + 20;
            if (i == first + ROWS - 1 && nfound > i + 1) { snprintf(t, sizeof t, "and %d more", nfound - i); text(px, W, H, 0, 20, r, Y + 2, 0xffa9b5cb, t); break; }
            if (here_) box(px, W, r - 12, Y - 2, rw + 24, 36, 10, PICK);
            text(px, W, H, here_, 23, r, Y, here_ ? 0xffffffff : 0xffe4e9f4, fit(here_, 23, g->name, rw - 130));
            box(px, W, r + rw - pw, Y + 4, pw, 23, 11, here_ ? 0xffffffff : c); text(px, W, H, 1, 15, r + rw - pw + 10, Y + 6, here_ ? c : 0xffffffff, k);
        }
    }
    if (inlist) {
        static const Hint list[] = { { 0, "Up / Down", "Choose" }, { "A", "Enter", "Play" }, { "Hold A", "Hold Enter", "Settings" }, { "X", "F2", "Show the games" }, { "B", "Esc", "Back to the letters" } };
        if (msg_until > SDL_GetTicks()) centred(0, 24, 672, 0xffffd166, msg); else hints(674, list, 5);
        return;
    }
    Hint h[5]; int n = 0; if (!typed) { h[n++] = (Hint){ 0, "Arrows", "Choose" }; h[n++] = (Hint){ "A", "Enter", "Press this key" }; }
    h[n++] = (Hint){ "Y", "Backspace", "Delete" }; h[n++] = typed ? (Hint){ "X", "Enter", "Show the games" } : (Hint){ "X", "F2", "Show the games" }; h[n++] = (Hint){ "B", "Esc", *query ? "Stop searching" : "Back" };
    if (msg_until > SDL_GetTicks()) centred(0, 24, 672, 0xffffd166, msg); else hints(674, h, n);
}
static void draw_help(void) {
    static const Hint choose[] = { { 0, "Arrows", "Choose a game" }, { "L / R", "Tab", "All, Favourites, WHDLoad or ADF" }, { 0, "Up / Down", "Next letter, in the carousel" }, { 0, "Left / Right", "Next letter, in the list" }, { 0, "A to Z", "Go to a letter" }, { "A", "Enter", "Play" }, { "B", "F7", "Saved games" },
        { "Y", "F1", "Favourite, on or off" }, { "X", "F2", "Search by name" }, { 0, "F8", "Next layout: carousel, tiles, list" }, { "Hold A", "F3", "Settings for this game" }, { 0, "F5", "Change the theme" }, { "MENU", "Esc", "Menu" } };
    static const Hint home = { "HOME", 0, "Pause and come back here" }, again = { "HOME", "F6", "Resume, once you are back here" }, disk = { "HOME + R", 0, "Next disk, if the game asks for it" };
    static const char *const save[] = { "1.  In the game, press HOME.", "2.  Press B to see the four slots.", "3.  Choose an empty slot and press A." }, *const load[] = { "1.  Choose a game with this mark and press B.", "2.  Choose the slot and press A." },
        *const note[] = { "A paused game that is not in a slot is lost", "when you switch off or start another game." };
    int x = 40, y = 28, l = x + 36, m = 690; panel_box(x, y, W - 2 * x, 628); both = 1;
    HEAD(l, y + 20, "Choosing a game"); for (int i = 0; i < 13; i++) hint(px, l, y + 64 + i * 42, choose + i, 0xffe4e9f4);
    HEAD(m, y + 20, "While you play"); hint(px, m, y + 66, &home, 0xffe4e9f4); bars(m + hint(px, m, y + 108, &again, 0xffe4e9f4) + 26, y + 123, 11); hint(px, m, y + 150, &disk, 0xffe4e9f4);
    HEAD(m, y + 208, "Saving a game"); for (int i = 0; i < 3; i++) text(px, W, H, 0, 22, m, y + 250 + i * 34, 0xffe4e9f4, save[i]);
    HEAD(m, y + 370, "Going back to a saved game"); for (int i = 0; i < 2; i++) text(px, W, H, 0, 22, m, y + 412 + i * 34, 0xffe4e9f4, load[i]);
    floppy(m + textw(0, 22, load[0]) + 26, y + 427, 11);
    for (int i = 0; i < 2; i++) text(px, W, H, 0, 20, m, y + 500 + i * 28, 0xffffd9a0, note[i]);
    both = 0; button(px, m, y + 574, "A", 1); text(px, W, H, 0, 19, m + 38, y + 576, 0xffa9b5cb, "gamepad"); button(px, m + 134, y + 574, "F1", 0); text(px, W, H, 0, 19, m + 180, y + 576, 0xffa9b5cb, "keyboard");
    static const Hint keys[] = { { "B", "Esc", "Back" } }; hints(674, keys, 1); text(px, W, H, 0, 20, x + 6, 676, 0xffa9b5cb, "Amiga Game Manager " VERSION);
}
static void loading(const Game *g, int resume) {                       /* stays up for two seconds, before the emulator takes the screen */
    static const Hint keys[] = { { "HOME", 0, "Pause the game and come back here" }, { "HOME + R", 0, "Next disk: hold HOME, press R, let go of both and wait 3 seconds" } };
    int warn = !told && !resume; memcpy(px, back, W * H * 4);
    if (g->pic) { shadow(W / 2, 254, 1, 1); blit(g->pic, W / 2, 254, 1, 0); }
    centred(0, 22, 480, 0xffffd166, resume ? "Resuming" : "Loading"); centred(1, 42, 504, 0xffffffff, g->name);
    const char *file = strrchr(g->path, '/'); centred(0, 20, 556, 0xffb9c4d8, fit(0, 20, file ? file + 1 : g->path, W - 130));      /* the first disk, for a game on several */
    if (resume) centred(0, 24, 594, 0xffb9c4d8, "The game comes back where you left it.");
    if (warn) {                                              /* only with the first game ever, and longer */
        centred(1, 28, 592, 0xffffd166, "The screen can go black for half a minute or more while a game loads. That is normal.");
        centred(0, 22, 630, 0xffb9c4d8, "Please wait for the game to appear. This message is only shown once.");
    }
    hints(warn ? 668 : 640, keys, g->type == ADF && g->ndisks > 1 ? 2 : 1);
}
/* ---------- the backgrounds, drawn once. F5 opens the list of themes. All are made here from sums, with no artwork or logos of others ---------- */
enum { LW = W / 4, LH = H / 4 };                             /* some are drawn in big pixels, four screen pixels wide */
static void dot(int x, int y, uint32_t c) { if (x >= 0 && y >= 0 && x < LW && y < LH) for (int j = 0; j < 4; j++) for (int i = 0; i < 4; i++) back[(y * 4 + j) * W + x * 4 + i] = c; }
/* A few colours, mixed with a dot pattern as on a machine with a small palette. t is 0..n-1. */
static uint32_t dither(const uint32_t *pal, int n, float t, int x, int y) {
    static const uint8_t order[16] = { 0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5 };
    int k = t + (order[(y & 3) * 4 + (x & 3)] + 0.5f) / 16; return pal[k < 0 ? 0 : k >= n ? n - 1 : k];
}
static void stars(int count, int below, int step) {
    unsigned n = 7;
    for (int i = 0; i < count; i++) {
        n = n * 1103515245u + 12345; int x = (n >> 8) % (W - 4) / step * step; n = n * 1103515245u + 12345; int y = (n >> 8) % below / step * step, s = step > 1 ? step : 1 + (i % 9 == 0), b = 60 + (n >> 20) % 170;
        for (int k = 0; k < s * s; k++) if (y + s < H) { uint32_t *p = &back[(y + k / s) * W + x + k % s]; *p = mix(*p, 0xffffffff, b); }
    }
}
static void bar(int y, int h, uint32_t c) {                  /* one colour bar: dark, bright, dark */
    for (int j = 0; j < h; j++) { int t = j < h / 2 ? j : h - 1 - j; t = t * 512 / h; for (int x = 0; x < W; x++) if (y + j >= 0 && y + j < H) back[(y + j) * W + x] = t < 190 ? mix(0xff000000, c, t * 256 / 190) : mix(c, 0xffffffff, (t - 190) * 3); }
}
static float ridge(float x, float seed, float rough) {       /* the top of a row of hills, about -1..1 */
    return 0.55f * SDL_sinf(x * 0.021f + seed) + 0.3f * SDL_sinf(x * 0.053f + seed * 2.3f) + rough * (SDL_fabsf(SDL_fmodf(x * 0.09f + seed, 2) - 1) - 0.5f) + rough * 0.5f * (SDL_fabsf(SDL_fmodf(x * 0.23f + seed * 3, 2) - 1) - 0.5f);
}
static void make_back(void) {
    if (!back) { back = malloc(W * H * 4); px = malloc(W * H * 4); }
    if (look == BLUE) {
        static const uint32_t pal[] = { 0xff0055aa, 0xff004a99, 0xff004088 };
        for (int y = 0; y < LH; y++) for (int x = 0; x < LW; x++) dot(x, y, dither(pal, 3, y < 60 ? 0 : (y - 60) / 60.0f, x, y));
        return;
    }
    if (look == GREY) {                                      /* a pattern between two plain strips */
        for (int y = 0; y < LH; y++) for (int x = 0; x < LW; x++) dot(x, y, y == 26 ? 0xff000000 : y == 165 ? 0xffffffff : y < 26 || y > 165 ? 0xffaaaaaa : (x + y) & 1 ? 0xffa0a0a0 : 0xff949cac);
        return;
    }
    if (look == DEMO) {                                      /* stars and colour bars on black */
        static const uint32_t c[] = { 0xffe02020, 0xfff08020, 0xfff0e030, 0xff30c040, 0xff3070f0, 0xffb040e0 };
        for (int i = 0; i < W * H; i++) back[i] = 0xff000008;
        stars(260, H, 2); for (int k = 0; k < 6; k++) bar(230 + k * 26, 24, c[k]);
        bar(103, 6, 0xff40a0ff); bar(660, 6, 0xff40a0ff); return;
    }
    if (theme == DUSK) {                                     /* an evening sky with a low sun and rows of hills */
        static const uint32_t sky[] = { 0xff120c30, 0xff1e1145, 0xff34175a, 0xff541d68, 0xff7c2770, 0xffa8376c, 0xffd0525c, 0xffec7a4c, 0xfff8a850 };
        static const uint32_t hill[] = { 0xff6a2a66, 0xff44205a, 0xff281745, 0xff150f2c };
        for (int y = 0; y < LH; y++) for (int x = 0; x < LW; x++) dot(x, y, dither(sky, 9, y * 8.4f / 122, x, y));
        stars(80, 190, 4);
        for (int y = -30; y <= 30; y++) for (int x = -30; x <= 30; x++) if (x * x + y * y <= 900 && (y < 2 || (y + 40) % 7 > (y + 6) / 9)) dot(205 + x, 92 + y, mix(0xffffe08a, 0xfff0606a, (y + 30) * 4));
        for (int k = 0; k < 4; k++) for (int x = 0; x < LW; x++) {
            int top = 101 + k * 9 - ridge(x + k * 97, 1.3f + k * 1.9f, 0.9f - k * 0.15f) * (15 - k * 3); for (int y = top; y < LH; y++) dot(x, y, y == top ? mix(hill[k], 0xffffb070, 70 - k * 18) : hill[k]);
        }
    } else if (theme == GRID) {                              /* stars above a floor of light lines */
        enum { FAR_ = 430 };
        for (int y = 0; y < H; y++) for (int x = 0; x < W; x++) {
            uint32_t c = y < FAR_ ? mix(0xff060818, 0xff1c1f55, y * y / (FAR_ * FAR_ / 256)) : mix(0xff141a4a, 0xff070a1c, (y - FAR_) * 256 / (H - FAR_));
            if (y >= FAR_) {
                float z = 40.0f / (y - FAR_ + 1.5f), gx = SDL_fabsf(SDL_fmodf(SDL_fabsf((x - 640) * z / 40) + 0.5f, 1) - 0.5f) * 40 / z, gz = SDL_fmodf(z * 9, 1), wide = z * 9 / (y - FAR_ + 1.5f);
                float on = gx < 1.6f ? 1 : gz < wide * 1.6f ? 1 : 0, fade = (y - FAR_) / 40.0f; if (fade > 1) fade = 1;
                if (on > 0) c = mix(c, 0xff20c8e8, 110 * fade);
            }
            int glow = y < FAR_ ? FAR_ - y : (y - FAR_) * 3; if (glow < 90) c = mix(c, 0xff38d8f0, (90 - glow) * (90 - glow) / 50);
            back[y * W + x] = c;
        }
        stars(260, 330, 1);
    } else if (theme == COPPER) {                            /* colour bars and stars, like the demos */
        static const uint32_t hue[] = { 0xffd02030, 0xffe07a10, 0xffd8c020, 0xff20a040, 0xff2060d0, 0xff8030c0 };
        for (int i = 0; i < W * H; i++) back[i] = mix(0xff02030a, 0xff0a1030, i / W * 256 / H);
        stars(420, H - 2, 1); for (int i = 0; i < 6; i++) bar(190 + i * 34, 30, hue[i]);
    } else if (theme == PLASMA) {                            /* slow waves of colour, another favourite of the demos */
        static const uint32_t pal[] = { 0xff0c1038, 0xff14205c, 0xff1a3a80, 0xff1c5c98, 0xff2a7c9c, 0xff4a5ca8, 0xff6a3a9c, 0xff5a2478, 0xff341858, 0xff180f3a };
        for (int y = 0; y < LH; y++) for (int x = 0; x < LW; x++) {
            float v = SDL_sinf(x * 0.035f) + SDL_sinf((y * 0.8f + x * 0.4f) * 0.05f) + SDL_sinf(SDL_sqrtf((x - 230.0f) * (x - 230.0f) + (y - 40.0f) * (y - 40.0f)) * 0.06f) + SDL_sinf(SDL_sqrtf((x - 60.0f) * (x - 60.0f) + (y - 150.0f) * (y - 150.0f)) * 0.045f);
            dot(x, y, dither(pal, 10, SDL_fmodf((v + 4) * 2.2f, 9), x, y));
        }
    } else {                                                 /* rows of floppy disks */
        for (int y = 0; y < LH; y++) for (int x = 0; x < LW; x++) {
            int row = (y + 14) / 36, u = (x + 10 + (row & 1) * 20) % 40 - 8, v = (y + 14) % 36 - 6; uint32_t bg = mix(0xff10264a, 0xff0a1530, y * 256 / LH), c = bg;
            if (u >= 0 && u < 24 && v >= 0 && v < 24 && !(u + (23 - v) > 44)) {
                c = 0xff2b62b0; if (u == 0 || v == 0) c = 0xff5a90d8; else if (u == 23 || v == 23) c = 0xff1a4078;
                if (u >= 6 && u < 18 && v < 9) c = u >= 13 && u < 16 && v > 0 && v < 7 ? 0xff24406c : 0xffb8c2d0;       /* the metal slide */
                if (u >= 3 && u < 21 && v >= 12 && v < 23) c = v == 12 ? 0xffe07a30 : (v == 15 || v == 18) && u > 4 && u < 19 ? 0xff9aa4b4 : 0xffe8e6de;      /* the label */
                c = mix(bg, c, 120);
            }
            dot(x, y, c);
        }
    }
    /* calmer behind the words */
    for (int y = 0; y < H; y++) { int t = y < 130 ? (130 - y) * 2 : y > 460 ? (y - 460) * 3 : 0, most = theme == DUSK ? y < 130 ? 120 : 60 : theme == DISKETTES ? 205 : 170; if (t > most) t = most; for (int x = 0; t && x < W; x++) back[y * W + x] = mix(back[y * W + x], 0xff080a18, t); }
}

/* ---------- the screen: SDL window, and on the THEA1200 (driver malifb) OpenGL ES on top ---------- */
static SDL_Window *win; static SDL_Renderer *ren; static SDL_Texture *tex; static int mali;
static void *dpy, *surf, *ctx; static struct { unsigned short w, h; } native; static int glw, glh;
static void *egl, *gles;
#define F(lib, ret, name, args) static ret (*name) args; 
F(egl, void *, eglGetDisplay, (void *)) F(egl, unsigned, eglInitialize, (void *, int *, int *)) F(egl, unsigned, eglBindAPI, (unsigned))
F(egl, unsigned, eglChooseConfig, (void *, const int *, void **, int, int *)) F(egl, void *, eglCreateWindowSurface, (void *, void *, void *, const int *))
F(egl, void *, eglCreateContext, (void *, void *, void *, const int *)) F(egl, unsigned, eglMakeCurrent, (void *, void *, void *, void *))
F(egl, unsigned, eglSwapBuffers, (void *, void *)) F(egl, unsigned, eglSwapInterval, (void *, int)) F(egl, unsigned, eglQuerySurface, (void *, void *, int, int *))
F(egl, unsigned, eglDestroySurface, (void *, void *)) F(egl, unsigned, eglDestroyContext, (void *, void *)) F(egl, unsigned, eglTerminate, (void *)) F(egl, int, eglGetError, (void))
F(gl, unsigned, glCreateShader, (unsigned)) F(gl, void, glShaderSource, (unsigned, int, const char *const *, const int *)) F(gl, void, glCompileShader, (unsigned))
F(gl, unsigned, glCreateProgram, (void)) F(gl, void, glAttachShader, (unsigned, unsigned)) F(gl, void, glLinkProgram, (unsigned)) F(gl, void, glUseProgram, (unsigned))
F(gl, void, glGetProgramiv, (unsigned, unsigned, int *)) F(gl, void, glBindAttribLocation, (unsigned, unsigned, const char *))
F(gl, void, glVertexAttribPointer, (unsigned, int, unsigned, unsigned char, int, const void *)) F(gl, void, glEnableVertexAttribArray, (unsigned))
F(gl, void, glGenTextures, (int, unsigned *)) F(gl, void, glBindTexture, (unsigned, unsigned)) F(gl, void, glTexParameteri, (unsigned, unsigned, int))
F(gl, void, glTexImage2D, (unsigned, int, int, int, int, int, unsigned, unsigned, const void *)) F(gl, void, glTexSubImage2D, (unsigned, int, int, int, int, int, unsigned, unsigned, const void *))
F(gl, void, glViewport, (int, int, int, int)) F(gl, void, glDrawArrays, (unsigned, int, int)) F(gl, const unsigned char *, glGetString, (unsigned)) F(gl, unsigned, glGetError, (void))
#undef F
static int gl_load(void) {
    egl = dlopen("libEGL.so", RTLD_NOW | RTLD_GLOBAL); if (!egl) egl = dlopen("libEGL.so.1", RTLD_NOW | RTLD_GLOBAL);
    gles = dlopen("libGLESv2.so", RTLD_NOW | RTLD_GLOBAL); if (!gles) gles = dlopen("libGLESv2.so.2", RTLD_NOW | RTLD_GLOBAL);
    if (!egl || !gles) { lg("graphics library: %s", dlerror()); return 0; }
#define L(l, n) if (!(*(void **)&n = dlsym(l, #n))) { lg("missing: " #n); return 0; }
    L(egl, eglGetDisplay) L(egl, eglInitialize) L(egl, eglBindAPI) L(egl, eglChooseConfig) L(egl, eglCreateWindowSurface) L(egl, eglCreateContext)
    L(egl, eglMakeCurrent) L(egl, eglSwapBuffers) L(egl, eglSwapInterval) L(egl, eglQuerySurface) L(egl, eglDestroySurface) L(egl, eglDestroyContext) L(egl, eglTerminate) L(egl, eglGetError)
    L(gles, glCreateShader) L(gles, glShaderSource) L(gles, glCompileShader) L(gles, glCreateProgram) L(gles, glAttachShader) L(gles, glLinkProgram) L(gles, glUseProgram)
    L(gles, glGetProgramiv) L(gles, glBindAttribLocation) L(gles, glVertexAttribPointer) L(gles, glEnableVertexAttribArray) L(gles, glGenTextures) L(gles, glBindTexture)
    L(gles, glTexParameteri) L(gles, glTexImage2D) L(gles, glTexSubImage2D) L(gles, glViewport) L(gles, glDrawArrays) L(gles, glGetString) L(gles, glGetError)
#undef L
    return 1;
}
static unsigned shader(unsigned kind, const char *src) { unsigned s = glCreateShader(kind); glShaderSource(s, 1, &src, 0); glCompileShader(s); return s; }
static int gl_open(void) {
    static const int want[] = { 0x3024, 8, 0x3023, 8, 0x3022, 8, 0x3021, 8, 0x3033, 4, 0x3040, 4, 0x3038 }, es2[] = { 0x3098, 2, 0x3038 };
    static const float quad[] = { -1, 1, 1, 1, -1, -1, 1, -1 };
    if (!eglGetDisplay && !gl_load()) return 0;
    void *cfg; int n = 0, ok = 0; unsigned p, t;
    native.w = glw; native.h = glh; ctx = surf = 0;
    if (!(dpy = eglGetDisplay(0)) || !eglInitialize(dpy, 0, 0)) goto bad;
    eglBindAPI(0x30a0);
    if (!eglChooseConfig(dpy, want, &cfg, 1, &n) || n < 1) goto bad;
    /* on the THEA1200 a window is just its size; on a PC (test only) it is an X window */
    void *nw = getenv("CAR_XWIN") ? (void *)(uintptr_t)strtoul(getenv("CAR_XWIN"), 0, 0) : (void *)&native;
    if (!(surf = eglCreateWindowSurface(dpy, cfg, nw, 0)) || !(ctx = eglCreateContext(dpy, cfg, 0, es2)) || !eglMakeCurrent(dpy, surf, surf, ctx)) goto bad;
    eglQuerySurface(dpy, surf, 0x3057, &glw); eglQuerySurface(dpy, surf, 0x3056, &glh); eglSwapInterval(dpy, 1);
    p = glCreateProgram();
    glAttachShader(p, shader(0x8b31, "attribute vec2 a;varying vec2 v;void main(){v=vec2(a.x+1.0,1.0-a.y)*0.5;gl_Position=vec4(a,0.0,1.0);}"));
    glAttachShader(p, shader(0x8b30, "precision mediump float;varying vec2 v;uniform sampler2D s;void main(){gl_FragColor=vec4(texture2D(s,v).bgr,1.0);}"));
    glBindAttribLocation(p, 0, "a"); glLinkProgram(p); glGetProgramiv(p, 0x8b82, &ok);
    if (!ok) { lg("shader problem"); return 0; }
    glUseProgram(p); glVertexAttribPointer(0, 2, 0x1406, 0, 0, quad); glEnableVertexAttribArray(0);
    glGenTextures(1, &t); glBindTexture(0xde1, t);
    glTexParameteri(0xde1, 0x2801, 0x2601); glTexParameteri(0xde1, 0x2800, 0x2601); glTexParameteri(0xde1, 0x2802, 0x812f); glTexParameteri(0xde1, 0x2803, 0x812f);
    glTexImage2D(0xde1, 0, 0x1908, W, H, 0, 0x1908, 0x1401, 0); glViewport(0, 0, glw, glh);
    lg("screen %dx%d, %s", glw, glh, glGetString(0x1f01)); return 1;
bad:
    lg("EGL problem %x", eglGetError()); return 0;
}
static SDL_GameController *pads[8]; static SDL_Joystick *joys[8];
static void open_pads(void) {
    for (int i = 0; i < 8; i++) { if (pads[i]) SDL_GameControllerClose(pads[i]); if (joys[i]) SDL_JoystickClose(joys[i]); pads[i] = 0; joys[i] = 0; }
    for (int i = 0; i < SDL_NumJoysticks() && i < 8; i++) {
        if (SDL_IsGameController(i)) pads[i] = SDL_GameControllerOpen(i); else joys[i] = SDL_JoystickOpen(i);
        lg("pad: %s%s", SDL_JoystickNameForIndex(i), pads[i] ? "" : " (no known layout)");
    }
}
static int video_open(void) {
    if (SDL_InitSubSystem(SDL_INIT_VIDEO | SDL_INIT_GAMECONTROLLER)) { lg("video: %s", SDL_GetError()); return 0; }
    const char *drv = SDL_GetCurrentVideoDriver(); mali = (drv && !strcasecmp(drv, "malifb")) || getenv("CAR_XWIN"); lg("video driver: %s", drv);
    win = SDL_CreateWindow("Games", 0, 0, W, H, SDL_WINDOW_SHOWN | (mali ? SDL_WINDOW_FULLSCREEN_DESKTOP : 0));
    if (!win) { lg("window: %s", SDL_GetError()); return 0; }
    SDL_GetWindowSize(win, &glw, &glh);
    if (mali) { if (!gl_open()) return 0; }
    else {
        ren = SDL_CreateRenderer(win, -1, 0); if (!ren) { lg("screen: %s", SDL_GetError()); return 0; }
        tex = SDL_CreateTexture(ren, SDL_PIXELFORMAT_ARGB8888, SDL_TEXTUREACCESS_STREAMING, W, H);
    }
    SDL_ShowCursor(0);
    SDL_GameControllerAddMappingsFromFile("/usr/share/manhattan/data/gamecontrollerdb.txt");
    open_pads(); return 1;
}
static void video_close(void) {
    for (int i = 0; i < 8; i++) { if (pads[i]) SDL_GameControllerClose(pads[i]); if (joys[i]) SDL_JoystickClose(joys[i]); pads[i] = 0; joys[i] = 0; }
    if (mali && dpy) { eglMakeCurrent(dpy, 0, 0, 0); if (ctx) eglDestroyContext(dpy, ctx); if (surf) eglDestroySurface(dpy, surf); eglTerminate(dpy); dpy = 0; }
    if (ren) { SDL_DestroyRenderer(ren); ren = 0; }
    if (win) { SDL_DestroyWindow(win); win = 0; }
    SDL_QuitSubSystem(SDL_INIT_VIDEO | SDL_INIT_GAMECONTROLLER);
}
static void show(void) {
    static int shot; const char *s = getenv("CAR_SHOT");
    if (s) { char *p = fmt("%s/%03d.bmp", s, shot++); SDL_Surface *f = SDL_CreateRGBSurfaceWithFormatFrom(px, W, H, 32, W * 4, SDL_PIXELFORMAT_ARGB8888); SDL_SaveBMP(f, p); SDL_FreeSurface(f); free(p); }
    if (mali) { glTexSubImage2D(0xde1, 0, 0, 0, W, H, 0x1908, 0x1401, px); glDrawArrays(5, 0, 4); eglSwapBuffers(dpy, surf); }
    else { SDL_UpdateTexture(tex, 0, px, W * 4); SDL_RenderCopy(ren, tex, 0, 0); SDL_RenderPresent(ren); }
}

/* ---------- starting a game ---------- */
static unsigned le(const uint8_t *p, int n) { unsigned v = 0; while (n--) v = v << 8 | p[n]; return v; }
/* Reads the header of the next file in an .lha, from place at on. Gives its name with its folder, or 0 at the end. */
static char *lha_next(FILE *f, long *at) {
    uint8_t h[4096]; char name[600] = "", dir[600] = ""; if (*at < 0) return 0; fseek(f, *at, SEEK_SET);
    int got = fread(h, 1, sizeof h, f); if (got < 24 || !h[0]) return 0;
    if (h[2] != '-' || h[6] != '-') { lg("lha: strange header at %ld", *at); return 0; }
    long packed = le(h + 7, 4), size; int lev = h[20], ext = 0;
    if (lev == 2) { size = le(h, 2) + packed; ext = 24; }
    else {
        size = h[0] + 2 + packed; int n = h[21]; if (22 + n < got) snprintf(name, sizeof name, "%.*s", n, (char *)h + 22);
        if (lev == 1) ext = h[0];
    }
    while (ext && ext + 5 < got) {
        int n = le(h + ext, 2); if (n < 3 || ext + n > got) break;
        char *d = h[ext + 2] == 1 ? name : h[ext + 2] == 2 ? dir : 0;
        if (d) { snprintf(d, 600, "%.*s", n - 3, (char *)h + ext + 3); for (char *c = d; *c; c++) if (*(uint8_t *)c == 0xff) *c = '/'; }
        ext += n;
    }
    for (char *c = name; *c; c++) if (*c == '\\') *c = '/';          /* old archives keep the folder in the name */
    int dl = strlen(dir); *at = size < 22 ? -1 : *at + size;
    return fmt("%s%s%s", dir, dl && dir[dl - 1] != '/' ? "/" : "", name);
}
/* Finds the .slave files in an .lha by reading only its headers. Prefers the one called want. */
static char *find_slave(const char *lha, const char *want) {
    FILE *f = fopen(lha, "rb"); char *best = 0, *full; if (!f) return 0;
    for (long at = 0; (full = lha_next(f, &at)); ) {
        int nl = strlen(full); char *base = strrchr(full, '/'); base = base ? base + 1 : full;
        if (nl <= 6 || strcasecmp(full + nl - 6, ".slave")) { free(full); continue; }
        int hit = want && !strcasecmp(base, want);
        if (!best || hit) { free(best); best = full; } else free(full);
        if (hit) break;
    }
    fclose(f); return best;
}
/* WHDLoad's own site has packages that only install a game from its disks. They have the slave, but not the game, so WHDLoad can't start them.
   Such a file has an installer beside its slave, and there no folder data, first disk or program with the slave's name. The Companion has the same rule (lha.go). */
static int only_installer(const Game *g) {
    if (g->type != WHDLOAD || find_db(g->file)) return 0;                 /* everything in the package's list has its game */
    char *slave = find_slave(g->path, 0), *s = slave ? strrchr(slave, '/') : 0, *full; int dir = s ? s - slave + 1 : 0, stem = slave ? (int)strlen(slave) - 6 : 0, inst = 0, game = 0;
    FILE *f = slave ? fopen(g->path, "rb") : 0;
    if (f) for (long at = 0; !game && (full = lha_next(f, &at)); free(full)) {
        if (strncasecmp(full, slave, dir)) continue;
        char *n = full + dir; int nl = strlen(n);
        game = !strncasecmp(n, "data/", 5) || !strcasecmp(n, "disk.1") || ((int)strlen(full) == stem && !strncasecmp(full, slave, stem));
        if (strchr(n, '/') || (nl > 5 && !strcasecmp(n + nl - 5, ".info"))) continue;
        inst |= !strcasecmp(n, "install") || !strncasecmp(n, "install-", 8) || !strncasecmp(n, "install_", 8) || (nl > 7 && !strcasecmp(n + nl - 7, ".islave"));
    }
    if (f) fclose(f);
    free(slave); return inst && !game;
}
/* Retro Games' package has WHDLoad in boot-data.zip. A file AGM Data/WHDLoad/WHDLoad on the stick is used instead: the Amiga looks in game/boot/C first. */
static int copy_file(const char *from, const char *to);
static void newer_whdload(void) {
    char *from = own_file("WHDLoad/WHDLoad", R_OK), *to = fmt("%s/game/boot/C/WHDLoad", here); long n = 0; unlink(to);
    char *b = from ? readfile(from, 1 << 20, &n) : 0, *v = b ? memmem(b, n, "$VER: WHDLoad ", 14) : 0;
    if (b && (n < 1000 || memcmp(b, "\0\0\3\363", 4) || !v)) lg("AGM Data/WHDLoad/WHDLoad is not the WHDLoad program, so it is not used");
    else if (b) { if (copy_file(from, to) && !chmod(to, 0755)) lg("WHDLoad %.*s from AGM Data/WHDLoad", (int)strcspn(v + 14, "\r\n"), v + 14); else { unlink(to); lg("the newer WHDLoad could not be copied"); } }
    free(b); free(from); free(to);
}
#define ROM7 "kick40063.A600"                               /* Kickstart 3.1 for a 68000: WHDLoad needs 2.0 or newer */
static int prepare(Game *g, char *cfg) {
    int slow = speed_of(g) == SLOW;
    if (slow) { char *rom = fmt("%s/game/package/Kickstarts/" ROM7, here); int no = access(rom, R_OK); free(rom); if (no) { tell("7 MHz needs %s in THEA1200/Kickstarts on the stick", ROM7); return 0; } }
    char *p, *slave, *sub, *base; Db *b = find_db(g->file); FILE *f;
    char *want = b ? tagval(b->entry, b->end, "slave_default") : 0, *data = 0;
    slave = find_slave(g->path, want); if (!slave) { tell("There is no WHDLoad .slave file in %.80s.lha", g->file); return 0; }
    sub = strdup(slave); base = strrchr(sub, '/'); if (base) *base++ = 0; else { base = slave; *sub = 0; }
    if (b) for (const char *s = b->entry; (s = memmem(s, b->end - s, "<slave number", 13)); s += 13) {   /* settings for this slave */
        const char *e = memmem(s, b->end - s, "</slave>", 8); if (!e) break;
        char *n = tagval(s, e, "filename"); if (is(n, base)) { data = tagval(s, e, "datapath"); break; }
    }
    lg("slave %s, data %s, %s", slave, data ? data : "-", b ? "in game list" : "not in game list");
    static const char *const d[] = { "game", "game/boot", "game/boot/S", "game/boot/C", "game/boot/Libs", "game/boot/Devs" };
    for (int i = 0; i < 6; i++) { p = fmt("%s/%s", here, d[i]); mkdir(p, 0755); free(p); }
    char *lnk = fmt("%s/game/game.lha", here), *kick = fmt("%s/game/boot/Devs/Kickstarts", here), *k = fmt("%s/Kickstarts", whd);
    unlink(lnk); unlink(kick); p = fmt("%s/game/boot/whdload.txt", here); unlink(p); free(p); p = fmt("%s/game/boot/finished", here); unlink(p); free(p); int bad = symlink(g->path, lnk) | symlink(k, kick); free(lnk); free(kick); free(k);
    newer_whdload();
    p = fmt("%s/game/boot/S/Startup-Sequence", here); f = fopen(p, "w"); free(p); if (!f || bad) { tell("No room in memory to prepare the game"); if (f) fclose(f); return 0; }
    /* the first thing on the Amiga screen, while it unpacks the game: *E[ starts a screen command, *N a new line */
    char name[80], *o = name;
    for (const char *c = g->name; *c && o < name + 60; ) { int u = utf(&c); if (u >= 32 && u < 127 && u != '*' && u != '"') *o++ = u; }
    *o = 0;
    fprintf(f, "Echo \"*E[0 p*E[H*E[J*N*N*N*N   *E[1mLoading %s*E[0m%s\"\n", name,
            told == 1 ? "*N*N   The screen can go black for half a minute or more.*N   That is normal. Please wait for the game to appear." : "");
    fprintf(f, "FAILAT 999\nDH3:C/Assign C: DH3:C ADD\nDH3:C/Assign LIBS: DH3:Libs ADD\nCD \"Games:%s\"\n"
               "WHDLoad >DH0:whdload.txt SLAVE=\"Games:%s\" PRELOAD NOREQ NOWRITECACHE SPLASHDELAY=0", sub, slave);
    fprintf(f, " SAVEPATH=Saves:Savegames/ SAVEDIR=\"%s\"", sub);
    if (data && *data) fprintf(f, " DATA=\"%s\"", data);
    fprintf(f, "\nEcho >DH0:finished ok\nDH3:C/AmiQuit\n"); fclose(f);
    p = fmt("%s/whdboot/save-data", whd); mkdir(p, 0755); char *q = fmt("%s/Savegames", p); mkdir(q, 0755); free(p); free(q);

    if (!(f = fopen(cfg, "w"))) { tell("No room in memory to prepare the game"); return 0; }
    char *clock = hw(b, "CLOCK"), *z3 = hw(b, "Z3_RAM"); int fast = speed_of(g) == FAST;
    if (slow) fprintf(f, "kickstart_rom_file=%s/game/package/Kickstarts/" ROM7 "\nchipset=ecs\nchipmem_size=4\nbogomem_size=0\nfastmem_size=8\n"
               "z3mem_size=0\ncpu_model=68000\ncpu_24bit_addressing=true\ncpu_speed=real\n", here);
    else fprintf(f, "kickstart_rom_file=/usr/share/amiberry/kickstarts/kick40068.A1200\nchipset=aga\nchipmem_size=4\nbogomem_size=0\nfastmem_size=8\n"
               "z3mem_size=%d\ncpu_model=68020\ncpu_24bit_addressing=%s\ncpu_speed=%s\n", z3 ? atoi(z3) : 0, z3 ? "false" : "true", fast ? "max" : "real");
    if (clock && !fast && !slow) fprintf(f, "finegrain_cpu_speed=512\ncpu_multiplier=%d\n", 8);
    if (is(hw(b, "CPU_EXACT"), "TRUE")) add_exact(f, g, 1);
    fprintf(f, "ntsc=%s\nimmediate_blits=%s\n", is(hw(b, "NTSC"), "TRUE") ? "true" : "false", is(hw(b, "BLITTER"), "IMMEDIATE") ? "true" : "false");
    int mouse = is(hw(b, "PORT0"), "MOUSE"), cd32 = is(hw(b, "PORT1"), "CD32");
    fprintf(f, "nr_floppies=1\nfloppy0=\nfloppy0type=0\nshow_leds=no\nuse_gui=no\njoyport0=%s\njoyport0mode=%s\njoyport1=joy0\njoyport1mode=%s\n",
            mouse || SDL_NumJoysticks() < 2 ? "mouse0" : "joy1", mouse || SDL_NumJoysticks() < 2 ? "mousenowheel" : "djoy", cd32 ? "cd32joy" : "djoy");
    fprintf(f, "amiberry.ignore_gui=no\namiberry.gfx_auto_crop=true\namiberry.gfx_correct_aspect=1\nsound_max_buff=1024\n");
    if (b) for (const char *s = b->entry; (s = memmem(s, b->end - s, "joyport", 7)); ) {
        int n = strcspn(s, "\r\n <"); if (n < 200) fprintf(f, "%.*s\n", n, s); s += n;
    }
    add_settings(f, g);
    fprintf(f, "filesystem2=rw,DH0:DH0:%s/game/boot,10\nfilesystem2=ro,DH3:DH3:%s/game/package/whdboot/boot-data.zip,-10\n"
               "filesystem2=ro,DH1:Games:%s/game/game.lha,-20\nfilesystem2=rw,DH2:Saves:%s/game/package/whdboot/save-data,-30\n", here, here, here, here);
    fclose(f); free(clock); free(z3); free(want); free(slave); free(sub); return 1;
}
/* ---------- floppy games: the disks are copied to memory, so the files on the stick never change ---------- */
static int copy_file(const char *from, const char *to) {
    FILE *i = fopen(from, "rb"), *o = i ? fopen(to, "wb") : 0; static char b[1 << 16]; size_t n; int ok = o != 0;
    if (o) { while ((n = fread(b, 1, sizeof b, i)) > 0) if (fwrite(b, 1, n, o) != n) ok = 0; ok = ok && !ferror(i) && !fflush(o) && !fsync(fileno(o)); ok &= !fclose(o); }
    if (i) fclose(i);
    return ok;
}
/* Reads the .adf number want (in order of name) from a .zip. Gives how many there are, or 0 if the zip can't be used. */
typedef struct { char name[300]; unsigned at, packed, size, crc; int how; } Zipped;
static int zipcmp(const void *a, const void *b) { return strcasecmp(((Zipped *)a)->name, ((Zipped *)b)->name); }
static unsigned crc32_of(const uint8_t *p, long n) {
    unsigned c = ~0u; while (n--) { c ^= *p++; for (int i = 0; i < 8; i++) c = c >> 1 ^ (c & 1 ? 0xedb88320u : 0); } return ~c;
}
static int from_zip(const char *zip, int want, char **out, long *len) {
    long n = 0; uint8_t *z = (uint8_t *)readfile(zip, 64 << 20, &n); Zipped v[DISKS]; int count = 0; *out = 0; if (!z) return 0;
    long e = n - 22; while (e >= 0 && n - e < 66000 && memcmp(z + e, "PK\5\6", 4)) e--;
    if (e < 0 || memcmp(z + e, "PK\5\6", 4)) { free(z); return 0; }
    long at = le(z + e + 16, 4);
    for (int files = le(z + e + 10, 2); files-- && at + 46 <= n && !memcmp(z + at, "PK\1\2", 4); ) {
        uint8_t *h = z + at; int nl = le(h + 28, 2); if (at + 46 + nl > n) break;
        if (nl > 4 && nl < 300 && !strncasecmp((char *)h + 42 + nl, ".adf", 4) && !(h[8] & 1) && count < DISKS) {
            Zipped *q = &v[count++]; snprintf(q->name, sizeof q->name, "%.*s", nl, (char *)h + 46);
            q->how = le(h + 10, 2); q->crc = le(h + 16, 4); q->packed = le(h + 20, 4); q->size = le(h + 24, 4); q->at = le(h + 42, 4);
        }
        at += 46 + nl + le(h + 30, 2) + le(h + 32, 2);
    }
    qsort(v, count, sizeof *v, zipcmp);
    if (want < count) {
        Zipped *q = &v[want]; long d = q->at;
        if (d + 30 <= n && !memcmp(z + d, "PK\3\4", 4) && q->size && q->size <= 4 << 20) {
            d += 30 + le(z + d + 26, 2) + le(z + d + 28, 2);
            if (d <= n && q->packed <= (unsigned long)(n - d)) {
                char *o = malloc(q->size); int got = -1;
                if (q->how == 8) got = stbi_zlib_decode_noheader_buffer(o, q->size, (char *)z + d, q->packed);
                else if (!q->how && q->packed == q->size) { memcpy(o, z + d, q->size); got = q->size; }
                if (got == (int)q->size && crc32_of((uint8_t *)o, got) == q->crc) { *out = o; *len = got; } else free(o);
            }
        }
    }
    free(z); return count;
}
static int is_zip(const char *p) { int n = strlen(p); return n > 4 && !strcasecmp(p + n - 4, ".zip"); }
static int write_file(const char *p, const char *b, long n) { FILE *f = fopen(p, "wb"); if (!f) return 0; int ok = (long)fwrite(b, 1, n, f) == n; return !fclose(f) && ok; }
static char *saved_disk(const Game *g, int i) { char *n = fmt("Saved disks/%s/disk%d.adf", g->file, i + 1), *p = own_file(n, R_OK); free(n); return p; }
static int prepare_adf(Game *g, char *cfg) {
    for (int i = 0; i < DISKS; i++) { char *p = fmt("%s/game/disk%d.adf", here, i + 1); unlink(p); free(p); }
    if (g->ndisks == 1 && is_zip(g->disk[0])) {                /* all disks of a game can be in one .zip */
        char *b; long n; int k = from_zip(g->disk[0], 0, &b, &n); free(b);
        for (int i = 1; i < k; i++) { g->disk[i] = g->disk[0]; g->in[i] = i; g->num[i] = i + 1; g->ndisks = i + 1; }
    }
    for (int i = 0; i < g->ndisks; i++) {
        char *p = fmt("%s/game/disk%d.adf", here, i + 1), *s = saved_disk(g, i), *b = 0; long n = 0; int own = s && !access(s, R_OK);
        const char *from = own ? s : g->disk[i];
        if (is_zip(from)) from_zip(from, g->in[i], &b, &n); else b = readfile(from, 4 << 20, &n);
        int ok = b && n && write_file(p, b, n); lg("disk %d: %s%s", i + 1, from, ok ? "" : " (could not be read)");
        if (ok) g->sum[i] = crc32_of((uint8_t *)b, n);
        /* Kickstart 1.3 can't start a disk in the newer format that Kickstart 2 brought */
        if (ok && !i && !g->sure && g->machine == A500 && n > 4 && !memcmp(b, "DOS", 3) && b[3] >= 1 && b[3] <= 7) { g->machine = A500PLUS; lg("disk format %d, so Kickstart 2.04", b[3]); }
        free(b); free(p); free(s);
        if (!ok) { tell(is_zip(from) ? "No usable .adf in the .zip of disk %d" : "Disk %d could not be read", i + 1); return 0; }
    }
    const char *rom = machines[g->machine].rom; char *kick = *rom == '/' ? strdup(rom) : fmt("%s/game/package/Kickstarts/%s", here, rom);
    if (*rom != '/' && access(kick, R_OK)) { tell("%s: %s is not in THEA1200/Kickstarts on the stick", machines[g->machine].label, rom); free(kick); return 0; }
    char *p = fmt("%s/game/game.m3u", here); FILE *f = fopen(p, "w"); free(p); if (!f) { tell("No room in memory to prepare the game"); return 0; }
    for (int i = 0; i < g->ndisks; i++) fprintf(f, "disk%d.adf\n", i + 1);
    fclose(f); if (!(f = fopen(cfg, "w"))) { tell("No room in memory to prepare the game"); return 0; }
    fprintf(f, "kickstart_rom_file=%s\n%sfastmem_size=0\n", kick, machines[g->machine].cfg); free(kick);
    int drives = g->ndisks < 4 ? g->ndisks : 4;
    fprintf(f, "z3mem_size=0\ncpu_24bit_addressing=true\ncpu_speed=real\nfloppy_speed=%d\nnr_floppies=%d\n", speed_of(g) == FAST ? 800 : 100, drives);
    for (int i = 0; i < drives; i++) fprintf(f, "floppy%d=%s/game/disk%d.adf\nfloppy%dtype=0\n", i, here, i + 1, i);
    /* the sound of a drive stepping comes too fast at the higher speed and turns into a rattle, so only normal speed has it */
    if (speed_of(g) == FAST) for (int i = 0; i < 4; i++) fprintf(f, "floppy%dsound=0\n", i);
    fprintf(f, "show_leds=no\nuse_gui=no\njoyport0=%s\njoyport0mode=%s\njoyport1=joy0\njoyport1mode=djoy\n", SDL_NumJoysticks() < 2 ? "mouse0" : "joy1", SDL_NumJoysticks() < 2 ? "mousenowheel" : "djoy");
    fprintf(f, "amiberry.ignore_gui=no\namiberry.gfx_auto_crop=true\namiberry.gfx_correct_aspect=1\nsound_max_buff=1024\n");
    add_settings(f, g);
    fclose(f); return 1;
}
static void keep_disks(Game *g) {                            /* a game that saved on its disk: keep that copy on the stick */
    for (int i = 0; i < g->ndisks; i++) {
        char *p = fmt("%s/game/disk%d.adf", here, i + 1), *s = saved_disk(g, i); long n = 0; char *now = readfile(p, 4 << 20, &n);
        int changed = now && n && crc32_of((uint8_t *)now, n) != g->sum[i]; free(now);
        if (s && changed) {
            char *d = own_file("Saved disks", R_OK), *t = fmt("%s.new", s); if (d) mkdir(d, 0755);
            char *e = fmt("%s/%s", d ? d : "", g->file); mkdir(e, 0755); int ok = copy_file(p, t) && !rename(t, s);
            lg("disk %d changed: %s", i + 1, ok ? "kept" : "could not be kept"); if (!ok) tell("What the game saved could not be kept on the stick");
            free(d); free(t); free(e);
        }
        unlink(p); free(p); free(s);
    }
}
/* What WHDLoad printed, on one line. It only prints when something is wrong. */
static char *game_output(void) {
    char *p = fmt("%s/game/boot/whdload.txt", here), *t = readfile(p, 600, 0), *q = t; free(p); if (!t) return 0;
    for (char *s = t; *s; s++) if ((unsigned char)*s >= 32 && (unsigned char)*s < 127) *q++ = *s; else if (q > t && q[-1] != ' ') *q++ = ' ';
    while (q > t && q[-1] == ' ') q--;
    *q = 0; return t;
}
/* How much memory is free, for finding out about trouble that only comes after several games. */
static void memory(const char *when) {
    FILE *f = fopen("/proc/meminfo", "r"); char l[200]; long v, all_ = 0, left = 0; struct statfs t; if (!f) return;
    while (fgets(l, sizeof l, f)) { if (sscanf(l, "MemTotal: %ld", &v) == 1) all_ = v; else if (sscanf(l, "MemFree: %ld", &v) == 1 || sscanf(l, "Buffers: %ld", &v) == 1 || sscanf(l, "Cached: %ld", &v) == 1) left += v; }
    fclose(f); lg("memory %s: %ld of %ld MB free, %ld MB left in /tmp", when, left >> 10, all_ >> 10, statfs("/tmp", &t) ? -1 : (long)((uint64_t)t.f_bavail * t.f_bsize >> 20));
}
static void save_log(void) {                                /* onto the stick, so it is there even after a power-off */
    stick_open(); char *p = fmt("%s/log.txt", here); long n; char *t = readfile(p, 1 << 20, &n); free(p); if (!t) return;
    for (int u = 0; u < 4; u++) {
        p = fmt("%s/usb%d/AGM Data", mnt, u); if (!access(p, W_OK)) { char *o = fmt("%s/log.txt", p); FILE *f = fopen(o, "wb"); if (f) { fwrite(t, 1, n, f); fclose(f); } free(o); } free(p);
    }
    free(t); sync();
}
/* ---------- the THEA1200's own Workbench ----------
   In Workbench mode the THEA1200 starts thea1200_system.* from the stick, and puts its own Workbench there if there is none. The launcher's
   small starter has that name too. To make way, the THEA1200 gets to see the folder AGM Data/Workbench as if it were the whole stick, with
   everything else of the stick shown inside it, but not the starter. These are mounts, so they only exist in memory: after a power-off, or when
   the launcher starts, the stick is as it was. The starter is not renamed. The Workbench that the THEA1200 makes ends up in AGM Data/Workbench.
   If the mounts fail, the starter is renamed instead (to AGM Data/Start), which stays so until the launcher starts from Media Access. */
static char *stick(const char *sub) { char *l = own_file("", W_OK); if (!l) return 0; char *p = fmt("%s../%s", l, sub); free(l); return p; }
static int is_ours(const char *path) {                       /* the starter that came with the launcher? */
    const char *e = strrchr(path, '.'); struct stat st; if (!e || stat(path, &st)) return 0;
    if (!strcasecmp(e, ".hdf")) {                            /* our program is on it, in every version */
        long n = 0; char *b = st.st_size == 2 << 20 ? readfile(path, 2 << 20, &n) : 0; int ok = b && memmem(b, n, "LauncherStart", 13) != 0; free(b); return ok;
    }
    char *t = strcasecmp(e, ".uae") ? 0 : readfile(path, 100, 0); int ok = t && strstr(t, "Starts the game launcher") != 0; free(t); return ok;
}
/* Someone's own Workbench is at the top of the stick instead of our starter. Workbench mode starts that already, so nothing may move or hide it.
   The THEA1200 makes thea1200_system.uae and .vhd, others have an .hdf. If our .hdf and .uae were put beside such a .vhd, Workbench
   mode starts ours. ownWorkbench in the Companion's prepare.go is stricter: it then adds nothing. */
static int own_drive(void) {                                 /* a system drive that isn't ours */
    static const char *const f[] = { "thea1200_system.vhd", "thea1200_system.hdf" }; int own = 0;
    for (int i = 0; i < 2; i++) { char *p = stick(f[i]); own |= p && !access(p, F_OK) && !is_ours(p); free(p); }
    return own;
}
static int own_workbench(void) {
    char *h = stick("thea1200_system.hdf"), *u = stick("thea1200_system.uae"); int our = h && !access(h, F_OK) && is_ours(h), uae = u && !access(u, F_OK), theirs = uae && !is_ours(u);
    free(h); free(u); return our ? theirs && own_drive() : theirs || own_drive();
}
static int move_system(const char *from, const char *to, int ours) {      /* ours: 1 only the starter, 0 only the rest. Gives how many moved, or -1 */
    char *a = stick(from), *b = stick(to); DIR *d = a && b ? opendir(a) : 0; int n = 0; char *name[32]; int k = 0;
    if (d) { for (struct dirent *e; (e = readdir(d)) && k < 32; ) if (!strncasecmp(e->d_name, "thea1200_system.", 16)) name[k++] = strdup(e->d_name); closedir(d); }
    for (int i = 0; i < k; i++) {
        char *p = fmt("%s/%s", a, name[i]), *q = fmt("%s/%s", b, name[i]);
        if (is_ours(p) == ours && n >= 0) { int ok = access(q, F_OK) && (mkdir(b, 0755), !rename(p, q)); lg("%s: %s to %s: %s", name[i], from, to, ok ? "moved" : "could not be moved"); n = ok ? n + 1 : -1; }
        free(p); free(q); free(name[i]);
    }
    free(a); free(b); return n;
}
static int starter_back(void) {
    char *p = stick("AGM Data/Start/thea1200_system.hdf"); int away = p && !access(p, F_OK); free(p); if (!away) return 1;
    if (move_system(".", "AGM Data/Workbench", 0) < 0) return 0;
    char *now = stick("thea1200_system.hdf"); int newer = now && !access(now, F_OK); free(now);
    if (newer) {                                             /* a newer launcher was unzipped meanwhile: the starter set aside is not needed */
        static const char *const f[] = { "AGM Data/Start/thea1200_system.hdf", "AGM Data/Start/thea1200_system.uae" };
        for (int i = 0; i < 2; i++) { char *o = stick(f[i]); if (o && is_ours(o)) unlink(o); free(o); }
    } else if (move_system("AGM Data/Start", ".", 1) < 0) return 0;
    sync(); return 1;
}
static int make_way_renamed(void) {                          /* 1 if Workbench mode now starts the THEA1200's Workbench */
    int n = move_system(".", "AGM Data/Start", 1); if (n < 0 || (n > 0 && move_system("AGM Data/Workbench", ".", 0) < 0)) { starter_back(); return 0; }
    sync(); return 1;
}

static int apart;                                            /* the menu has mounts of its own, out of reach */
static int menupid;                                          /* the THEA1200's menu, from run.sh */
static void menu_view(void) {                                /* mount where the menu sees it, should it have mounts of its own. Only works before SDL starts its threads */
    char *a = fmt("/proc/%d/ns/mnt", menupid), x[80] = "", y[80] = ""; int f;
    if (menupid > 0 && readlink(a, x, sizeof x - 1) > 0 && readlink("/proc/self/ns/mnt", y, sizeof y - 1) > 0 && strcmp(x, y)) { f = open(a, O_RDONLY); apart = f < 0 || setns(f, CLONE_NEWNS); lg("the menu has mounts of its own: %s", apart ? strerror(errno) : "joined"); if (f >= 0) close(f); }
    free(a);
}
/* All places where something is mounted, the newest last. */
static int mounts(char **v, int max) {
    FILE *f = fopen("/proc/self/mountinfo", "r"); char l[4096]; int n = 0; if (!f) return 0;
    while (n < max && fgets(l, sizeof l, f)) {
        char p[2048]; if (sscanf(l, "%*s %*s %*s %*s %2047s", p) != 1) continue;
        char *q = p; for (char *c = p; *c; ) if (*c == '\\' && c[1] && c[2] && c[3]) { *q++ = (c[1] - '0') << 6 | (c[2] - '0') << 3 | (c[3] - '0'); c += 4; } else *q++ = *c++;
        *q = 0; v[n++] = strdup(p);
    }
    fclose(f); return n;
}
static int same(const char *a, const struct stat *b) { struct stat x; return !stat(a, &x) && x.st_dev == b->st_dev && x.st_ino == b->st_ino; }
static char *stick_root(void) { char *p = stick("."), *r_ = p ? realpath(p, 0) : 0; free(p); return r_; }
/* The THEA1200 may show its menu or its emulator only the folder AGM Data/Workbench itself, without what is mounted inside it (seen with 0.12).
   So that folder gets real copies of what the start disk needs, and an own file to know it by. */
#define VIEW_MARK ".launcher view"
static const char *const needed[] = { "Amiga Game Manager.adf", "Amiga Game Manager.cfg", "AGM Data/busybox", "AGM Data/text.ttf", "AGM Data/bold.ttf", "AGM Data/launcher", "AGM Data/run.sh", "AGM Data/start.sh", 0 };
static int has(const char *dir, const char *name) { char *p = fmt("%s/%s", dir, name); int ok = !access(p, F_OK); free(p); return ok; }
static int same_file(const char *a, const char *b) { struct stat x; return !stat(a, &x) && same(b, &x); }
static int copy_whole(const char *from, const char *to) {
    long n = 0; char *b = readfile(from, 8 << 20, &n); FILE *f = b ? fopen(to, "wb") : 0; int ok = f && fwrite(b, 1, n, f) == (size_t)n;
    if (f && fclose(f)) ok = 0;
    free(b); return ok;
}
static void mount_again(const char *root) {                  /* the whole stick is not mounted there any more: get it from its device */
    FILE *f = fopen("/proc/self/mountinfo", "r"); char l[4096], at[2048], type[64], dev[512], *found = 0, *kind = 0; if (!f) return;
    while (fgets(l, sizeof l, f)) { char *t = strstr(l, " - "); if (t && sscanf(l, "%*s %*s %*s %*s %2047s", at) == 1 && sscanf(t, " - %63s %511s", type, dev) == 2 && !strcmp(at, root) && *dev == '/') { free(found); free(kind); found = strdup(dev); kind = strdup(type); } }
    fclose(f); if (found) { int bad = mount(found, root, kind, 0, 0); lg("mount %s (%s) again: %s", found, kind, bad ? strerror(errno) : "done"); } free(found); free(kind);
}
/* Takes the mounts away again. Also after a power-off, for the empty folders and files that they were mounted on. */
static void whole_stick(void) {
    char *root = stick_root(), *view = root ? fmt("%s/AGM Data/Workbench", root) : 0, *v[1024]; struct stat w; int gone = 0;
    if (root && has(root, VIEW_MARK)) { free(view); view = strdup(root); lg("only Workbench's view of the stick is here"); }
    if (!root || stat(view, &w)) { free(root); free(view); return; }
    for (int again = 1, turn = 0; again && turn < 20; turn++) {
        int n = mounts(v, 1024); again = 0; char *in = fmt("%s/", view);
        for (int i = n - 1; i >= 0; i--) { if ((same(v[i], &w) || !strncmp(v[i], in, strlen(in))) && !umount2(v[i], MNT_DETACH)) again = 1, gone++; free(v[i]); }
        free(in);
    }
    if (gone) lg("the whole stick is back (%d mounts)", gone);
    if (has(root, VIEW_MARK) || !has(root, "AGM Data")) mount_again(root);
    if (has(root, VIEW_MARK) || !has(root, "AGM Data")) { lg("the whole stick could not be shown again"); free(root); free(view); return; }
    free(view); view = fmt("%s/AGM Data/Workbench", root);
    for (int i = 0; needed[i]; i++) { char *a = fmt("%s/%s", root, needed[i]), *b = fmt("%s/%s", view, needed[i]); if (has(view, VIEW_MARK) && !access(a, F_OK) && !same_file(a, b)) unlink(b); free(a); free(b); }
    { char *m = fmt("%s/%s", view, VIEW_MARK); unlink(m); free(m); }
    DIR *d = opendir(root);                                  /* only empty things that the stick itself has too */
    if (d) { for (struct dirent *e; (e = readdir(d)); ) if (*e->d_name != '.') { char *p = fmt("%s/%s", view, e->d_name); struct stat st; if (!lstat(p, &st)) { if (S_ISDIR(st.st_mode)) rmdir(p); else if (S_ISREG(st.st_mode) && !st.st_size) unlink(p); } free(p); } closedir(d); }
    free(root); free(view);
}
static int make_way_mounted(void) {
    char *root = stick_root(), *view = root ? fmt("%s/AGM Data/Workbench", root) : 0, *all_ = fmt("%s/view", here), *v[1024]; struct stat r0, w; int ok = 1, k = 0;
    if (!root || apart || has(root, VIEW_MARK)) return 0;
    mkdir(view, 0755); mkdir(all_, 0755); if (stat(root, &r0) || stat(view, &w)) return 0;
    DIR *d = opendir(root); char *work[8]; int nw = 0;       /* a Work drive from an earlier Workbench belongs with it */
    if (d) { int leave = own_drive();                        /* it belongs with someone's own drive, even if our starter was put beside that */
        for (struct dirent *e; (e = readdir(d)) && nw < 8; ) if (!leave && !strncasecmp(e->d_name, "thea1200_work.", 14)) work[nw++] = strdup(e->d_name); closedir(d); }
    for (int i = 0; i < nw; i++) {
        char *a = fmt("%s/%s", root, work[i]), *b = fmt("%s/%s", view, work[i]); struct stat st;
        if (!stat(b, &st) && !st.st_size) unlink(b);
        if (access(b, F_OK)) lg("%s goes to AGM Data/Workbench: %s", work[i], rename(a, b) ? strerror(errno) : "moved");
        free(a); free(b); free(work[i]);
    }
    { char *m = fmt("%s/%s", view, VIEW_MARK), *l = fmt("%s/AGM Data", view); FILE *f = fopen(m, "wb"); ok = f && fputs("Made by the launcher\n", f) >= 0; if (f && fclose(f)) ok = 0; mkdir(l, 0755); free(m); free(l); }
    for (int i = 0; ok && needed[i]; i++) { char *a = fmt("%s/%s", root, needed[i]), *b = fmt("%s/%s", view, needed[i]); if (!copy_whole(a, b)) { lg("could not copy %s", needed[i]); ok = 0; } free(a); free(b); }
    sync(); d = opendir(root);
    if (d) {
        for (struct dirent *e; ok && (e = readdir(d)); ) {
            if (*e->d_name == '.' || !strncasecmp(e->d_name, "thea1200_system.", 16) || !strncasecmp(e->d_name, "thea1200_work.", 14) || !strcasecmp(e->d_name, "System Volume Information")) continue;
            char *from = fmt("%s/%s", root, e->d_name), *to = fmt("%s/%s", view, e->d_name); struct stat st;
            if (!stat(from, &st)) {
                if (S_ISDIR(st.st_mode)) mkdir(to, 0755); else { int f = open(to, O_CREAT | O_WRONLY, 0644); if (f >= 0) close(f); }
                if (mount(from, to, 0, MS_BIND, 0)) { lg("mount %s: %s", e->d_name, strerror(errno)); ok = 0; } else k++;
            }
            free(from); free(to);
        }
        closedir(d);
    }
    if (ok && mount(view, all_, 0, MS_BIND | MS_REC, 0)) { lg("mount the view: %s", strerror(errno)); ok = 0; }
    /* everywhere the root of the stick is mounted: the menu's Linux and the emulator's have a place each */
    int n = ok ? mounts(v, 1024) : 0, places = 0;
    for (int i = 0; i < n; i++) { if (same(v[i], &r0)) { if (mount(all_, v[i], 0, MS_BIND | MS_REC, 0)) { lg("mount on %s: %s", v[i], strerror(errno)); ok = 0; } else { lg("Workbench's view of the stick is on %s", v[i]); places++; } } free(v[i]); }
    ok = ok && places && same(root, &w); lg("%d things of the stick in the view, %s", k, ok ? "ready" : "failed"); free(root); free(view); free(all_);
    if (!ok) whole_stick();
    return ok;
}

/* ---------- going on with a game: the emulator's own snapshot, restore.uss, .uae (its settings) and .png (a picture) ---------- */
static const char *const parts[] = { "png", "uae", "uss" };      /* .uss last: a place counts as filled once that is there */
static long filesize(const char *p) { struct stat st; return stat(p, &st) ? 0 : st.st_size; }
static char *snap_file(int i) { return fmt("%s/restore.%s", snap, parts[i]); }
static void drop_snapshot(void) { for (int i = 0; i < 3; i++) { char *p = snap_file(i); unlink(p); free(p); } paused = 0; }
static int snapshot_there(void) { char *a = snap_file(1), *b = snap_file(2); int ok = filesize(a) > 0 && filesize(b) > 0; free(a); free(b); return ok; }
static void open_panel(Game *g) {
    find_saves(g); panel = 1; slot = 0;
    for (int i = 0; i < SLOTS; i++) { char *p = g->saves >> i & 1 ? slot_file(g, i, "png") : 0; thumb(p, slotpic[i]); free(p); }
    if (paused == g) { while (slot < SLOTS - 1 && g->saves >> slot & 1) slot++; if (g->saves >> slot & 1) slot = 0; }      /* the first empty one to save in, */
    else while (slot < SLOTS - 1 && g->saves && !(g->saves >> slot & 1)) slot++;                                             /* or the first filled one to go on from */
}
static int save_slot(Game *g, int n) {
    stick_open(); char *d = own_file("Saved games", R_OK); int ok = d != 0; if (!d) return 0;
    mkdir(d, 0755); char *e = fmt("%s/%s", d, g->file); mkdir(e, 0755); free(d); free(e);
    char *to[3], *tmp[3];
    for (int i = 0; i < 3; i++) {                            /* all three complete before the old ones go */
        char *from = snap_file(i); to[i] = slot_file(g, n, parts[i]); tmp[i] = fmt("%s.new", to[i]);
        if (i || filesize(from)) ok = ok && copy_file(from, tmp[i]);
        free(from);
    }
    if (ok) { unlink(to[2]); unlink(to[0]); }
    for (int i = 0; i < 3; i++) { if (ok && filesize(tmp[i])) ok = !rename(tmp[i], to[i]); unlink(tmp[i]); free(to[i]); free(tmp[i]); }
    sync(); find_saves(g); lg("save %d of %s: %s", n + 1, g->file, ok ? "done" : "failed"); return ok;
}
static int load_slot(Game *g, int n) {
    int ok = 1; mkdir(snap, 0755); drop_snapshot();
    for (int i = 0; i < 3; i++) { char *from = slot_file(g, n, parts[i]), *to = snap_file(i); if (i || (from && filesize(from))) ok = from && ok && copy_file(from, to); free(from); free(to); }
    lg("load %d of %s: %s", n + 1, g->file, ok ? "done" : "failed"); if (!ok) drop_snapshot();
    return ok;
}
/* Which disk was in the first drive, by the emulator's settings in restore.uae. 0: the first disk, -1: not known. */
static int disk_in_drive(int ndisks) {
    char *p = snap_file(1), *t = readfile(p, 1 << 20, 0); int n = 0; free(p); if (!t) return -1;
    for (char *l = strtok(t, "\r\n"); l; l = strtok(0, "\r\n")) if (!strncmp(l, "floppy0=", 8)) { char *d = strrchr(l, '/'); if (!d || sscanf(d, "/disk%d.adf", &n) != 1) n = 0; }
    free(t); return n >= 1 && n <= ndisks ? n - 1 : -1;
}
/* What the emulator says about disks and the gamepad, for finding out why a disk doesn't change (#27). */
static void log_disks(void) {
    static const char *const logged[] = { "floppy", "nr_floppies", "diskimage", "amiberry.playlist", "joyport1" }; char *p = snap_file(1), *t = readfile(p, 1 << 20, 0); free(p); if (!t) return;
    for (char *l = strtok(t, "\r\n"); l; l = strtok(0, "\r\n")) for (unsigned i = 0; i < sizeof logged / sizeof *logged; i++) if (!strncmp(l, logged[i], strlen(logged[i]))) { lg("emulator: %.200s", l); break; }
    free(t);
}
static const char *const logged[] = { "cpu_speed", "cpu_model", "cachesize", "chipset", "kickstart_rom_file", "ntsc", "floppy_speed", "amiberry.gfx_auto_crop",
        "cpu_cycle_exact", "cpu_memory_cycle_exact", "immediate_blits", "joyport0", "joyport1mode", "joyport1autofire", "joyport1_amiberry_custom_none_b", "joyport1_amiberry_custom_none_x", "joyport1_amiberry_custom_none_y", "joyport1_amiberry_custom_none_leftshoulder", "joyport1_amiberry_custom_none_rightshoulder",
        "amiberry.scaling_method", "gfx_linemode" };
/* For the log, before a start: what the emulator is asked for. After a crash that is all there is. */
static void log_asked(const char *cfg) {
    char *t = readfile(cfg, 1 << 20, 0), o[1200] = ""; int n = 0;
    for (unsigned i = 0; t && i < sizeof logged / sizeof *logged; i++) {
        char *v = 0; int k = strlen(logged[i]); for (char *l = t; l; l = strchr(l, '\n'), l = l ? l + 1 : 0) if (!strncmp(l, logged[i], k) && l[k] == '=') v = l;      /* the last one counts */
        if (v && n < (int)sizeof o - 200) n += snprintf(o + n, 200, "%s%.*s", n ? ", " : "", (int)strcspn(v, "\r\n") > 190 ? 190 : (int)strcspn(v, "\r\n"), v);
    }
    lg("asked for: %s", o); free(t);
}
/* For the log: what the emulator made of the settings that can be chosen, by the file it wrote itself. */
static void log_settings(const char *cfg) {
    char *p = snap_file(1), *has = readfile(p, 1 << 20, 0), *want = readfile(cfg, 1 << 20, 0); free(p);      /* the last line counts, in both */
    for (unsigned i = 0; has && want && i < sizeof logged / sizeof *logged; i++) {
        char *v[2] = { 0 }; int n = strlen(logged[i]);
        for (int k = 0; k < 2; k++) for (char *l = k ? has : want; l; l = strchr(l, '\n'), l = l ? l + 1 : 0) if (!strncmp(l, logged[i], n) && l[n] == '=') v[k] = l + n + 1;
        if (v[0] || (v[1] && i < 8)) lg("emulator: %s=%.*s, asked for %.*s", logged[i], v[1] ? (int)strcspn(v[1], "\r\n") : 1, v[1] ? v[1] : "-", v[0] ? (int)strcspn(v[0], "\r\n") : 1, v[0] ? v[0] : "-");
    }
    free(has); free(want);
}
/* What still has to be said when going on; all else is in restore.uae, also the playlist and which of its disks is in the drive. */
static char *resume_config(const char *cfg) {
    static const char *const keep[] = { "cpu_speed", "cpu_multiplier", "finegrain", "floppy_speed", "floppy0sound", "floppy1sound", "floppy2sound", "floppy3sound", "joyport", "amiberry.", "show_leds", "use_gui", "sound_" };
    char *p = fmt("%s/game/again.cfg", here), *t = readfile(cfg, 1 << 20, 0); FILE *f = fopen(p, "w");
    if (t && f) for (char *l = strtok(t, "\n"); l; l = strtok(0, "\n")) for (unsigned i = 0; i < sizeof keep / sizeof *keep; i++) if (!strncmp(l, keep[i], strlen(keep[i]))) { fprintf(f, "%s\n", l); break; }
    if (f) fclose(f);
    free(t); return p;
}
/* Each emulator calls the THEA1200's menu through /tmp/amiprivd_sock. The menu is paused and never answers, so the calls wait in its queue. After six
   of them that is full, and the seventh game would wait forever (seen on the THEA1200). So each emulator gets sockets of its own in their place. */
enum { DOORS = 8 };
static struct { char name[110]; int type, listens; } door[DOORS]; static int ndoors;
/* Which local sockets the menu has, from the kernel's list. */
static void find_doors(void) {
    FILE *f = fopen("/proc/net/unix", "r"); char l[400], p[200]; unsigned flags, type, state; unsigned long ino; if (!f || menupid <= 0) { if (f) fclose(f); return; }
    while (fgets(l, sizeof l, f)) {
        *p = 0; if (sscanf(l, "%*s %*s %*s %x %x %x %lu %199[^\n]", &flags, &type, &state, &ino, p) < 4) continue;
        if (!*p) continue;
        char *d = fmt("/proc/%d/fd", menupid), a[80], b[80]; DIR *dir = opendir(d); struct dirent *e; int own = 0; snprintf(a, sizeof a, "socket:[%lu]", ino);
        while (dir && !own && (e = readdir(dir))) { char *q = fmt("%s/%s", d, e->d_name); long k = readlink(q, b, sizeof b - 1); free(q); if (k > 0) { b[k] = 0; own = !strcmp(a, b); } }
        if (dir) closedir(dir);
        free(d); if (!own) continue;
        int listens = flags >> 16 & 1, i = 0; while (i < ndoors && strcmp(door[i].name, p)) i++;      /* calls that wait or were answered have the same name */
        if (i < ndoors) { door[i].listens |= listens; continue; }
        if (ndoors == DOORS || strlen(p) >= 108) continue;
        snprintf(door[ndoors].name, sizeof door[0].name, "%s", p); door[ndoors].type = type; door[ndoors++].listens = listens;
    }
    fclose(f); for (int i = 0; i < ndoors; i++) lg("the menu's socket %s, type %d%s", door[i].name, door[i].type, door[i].listens ? ", listens" : "");
}
static char *own_door(int i) { return fmt("%s/door%d", here, i); }
static void own_doors(void) {                                /* in the new process, just before it becomes the emulator */
    int net = 0; if (!ndoors) return;
    if (unshare(CLONE_NEWNS) || mount(0, "/", 0, MS_REC | MS_PRIVATE, 0)) { lg("no mounts of its own: %s", strerror(errno)); return; }
    for (int i = 0; i < ndoors; i++) {
        struct sockaddr_un a = { AF_UNIX, "" }; char *own = own_door(i), *n = door[i].name; int hidden = *n == '@', done = 0; socklen_t len = sizeof a;
        if (hidden && !net && (net = unshare(CLONE_NEWNET) ? -1 : 1) < 0) lg("no network of its own: %s", strerror(errno));
        if (hidden) { memcpy(a.sun_path, n, strlen(n)); a.sun_path[0] = 0; len = offsetof(struct sockaddr_un, sun_path) + strlen(n); } else { snprintf(a.sun_path, sizeof a.sun_path, "%s", own); unlink(own); }
        int f = socket(AF_UNIX, door[i].type, 0);            /* stays open in the emulator */
        if (f < 0 || bind(f, (struct sockaddr *)&a, len) || (door[i].listens && listen(f, 5))) lg("no socket of its own for %s: %s", n, strerror(errno));
        else if (hidden) done = 1;
        else {
            char root[200], at[60]; snprintf(at, sizeof at, "/proc/%d/root", menupid); long k = readlink(at, root, sizeof root - 1); root[k > 1 ? k : 0] = 0; chmod(own, 0777);
            const char *in[] = { "", "/emulator", root };
            for (int j = 0; j < 2 + (*root && strcmp(root, "/emulator")); j++) {
                char *t = fmt("%s%s", in[j], n); struct stat b; if (*n == '/' && !stat(t, &b) && S_ISSOCK(b.st_mode) && !same(own, &b)) { if (mount(own, t, 0, MS_BIND, 0)) lg("%s: %s", t, strerror(errno)); else done++; } free(t);
            }
        }
        lg("the emulator gets its own %s: %s", n, done ? "yes" : "no"); free(own);
    }
    fflush(0);
}
static void child(char **arg) {
    static char *const env[] = { "EXTERNAL_FILES_DIR=/usr/share/amiberry", "WHDBOOT_SAVE_DATA=/tmp/amiberry/saves", 0 };
    for (int i = 3; i < 256; i++) close(i);
    own_doors();
    if (getenv("CAR_EMU")) { arg[0] = getenv("CAR_EMU"); execv(arg[0], arg); _exit(127); }
    if (chroot("/emulator") || chdir("/tmp")) _exit(126);
    /* the THEA1200 menu gives the emulator these same, smaller rights */
    struct __user_cap_header_struct h = { _LINUX_CAPABILITY_VERSION_3, 0 }; struct __user_cap_data_struct c[2];
    for (int i = 0; i < 4; i++) prctl(PR_CAPBSET_DROP, i, 0, 0, 0);
    if (!syscall(SYS_capget, &h, c)) { c[0].effective &= ~15; c[0].permitted &= ~15; c[0].inheritable &= ~15; syscall(SYS_capset, &h, c); }
    execve("/usr/bin/amiberry", arg, env); _exit(127);
}
static void play(Game *g, int resume) {
    char *cfg = fmt("%s/game/game.cfg", here), joy[32] = ""; int st = 0, major, minor; glob_t gl;
    int adf = g->type == ADF; uint32_t t0;
    if (!adf && !*whd) { tell("The THEA1200 WHDLoad package is not on the stick"); free(cfg); return; }
    { char *p = fmt("%s/game", here), *k = fmt("%s/package", p); mkdir(p, 0755); unlink(k); if (*whd && symlink(whd, k)) lg("no link to the package"); free(p); free(k); }
    lg("%s %s", resume ? "go on with" : "start", g->path); stick_open();
    if (!(adf ? prepare_adf(g, cfg) : prepare(g, cfg))) { free(cfg); return; }
    char *again = resume ? resume_config(cfg) : 0; if (!resume) { drop_snapshot(); log_asked(cfg); }
    if (resume && !adf) { char *p = fmt("%s/game/boot/whdload.txt", here); write_file(p, "", 0); free(p); }      /* WHDLoad has this open in the snapshot */
    if (!glob("/sys/class/input/js0/device/event*/dev", 0, 0, &gl)) {
        FILE *f = fopen(gl.gl_pathv[0], "r"); if (f) { if (fscanf(f, "%d:%d", &major, &minor) == 2) snprintf(joy, sizeof joy, "d:%x", minor); fclose(f); }
        globfree(&gl);
    }
    video_close();
    char *list = fmt("%s/game/game.m3u", here);              /* all disks: HOME + R puts the next one in the first drive, the emulator's own way (THEA1200 manual) */
    char *arg[] = { "/usr/bin/amiberry", "--playlist", list, "-bind-joysticks", joy, "-ssoe", "-G", "-controllerdb", "/usr/share/manhattan/data/gamecontrollerdb.txt",
        "-s", "amiberry.gfx_scale=dynamicfit", "-s", g->set[S_PIXELS] ? "amiberry.scaling_method=0" : "amiberry.scaling_method=1", "-s", "amiberry.gfx_dynamic_safe_zone=0", "-s", "input.mouse_sensitivity=0",
        "-s", "amiberry.power_led_gpio=", "-s", "amiberry.disk_led_gpio=/sys/class/gpio_sw/PL7/data", "-s", "amiberry.hdd_led_gpio=/sys/class/gpio_sw/PL6/data",
        "-s", "amiberry.ignore_gui=yes", "--model", (adf ? g->machine != A1200 : speed_of(g) == SLOW) ? "A500R130" : "A1200R310", "--config-overlay", cfg,
        "-s", "amiberry.allow_escape_quit_reset=yes", "-s", "amiberry.quit_key_hold_time=0", "-s", "amiberry.joyport_allow_quit=yes", 0 };
    char *test[] = { "", resume ? "-restore" : "--config", resume ? again : cfg, "-G", 0 }, **use = arg;
    if (resume) {                                            /* amiberry -restore, no disks and no model: the snapshot knows them */
        int n = 0; use = arg + 1; use[0] = arg[0]; use[1] = "-restore"; while (strcmp(use[n], "--model")) n++;
        while (use[n + 2]) { use[n] = use[n + 2]; n++; }
        use[n] = 0; for (n = 0; use[n]; n++) if (use[n] == cfg) use[n] = again;
    } else if (!adf || g->ndisks < 2) { use = arg + 2; use[0] = arg[0]; }
    memory("before the game"); save_log(); fflush(0); pid_t pid = fork(); t0 = SDL_GetTicks(); if (!pid) child(getenv("CAR_EMU") ? test : use);
    while (pid > 0 && waitpid(pid, &st, 0) < 0 && errno == EINTR);
    lg("emulator ended: signal %d, code %d", st & 127, st >> 8); free(list);
    if (!video_open()) { lg("screen did not come back"); exit(1); }
    /* the emulator gives other codes than 0 for a normal quit too, so go by what the Amiga side got to */
    char *fin = fmt("%s/game/boot/finished", here); int done = !adf && !access(fin, F_OK), ok = adf ? SDL_GetTicks() - t0 > 5000 : done; free(fin);
    /* left with HOME: the emulator wrote a snapshot. A WHDLoad game that ended by itself has nothing to go on with. */
    int again_ = !done && !(st & 127) && pid > 0 && snapshot_there();
    if (again_) { char *p = snap_file(0); thumb(p, pausedpic); free(p); paused = g; kept = 0; } else drop_snapshot();
    lg("snapshot: %s", again_ ? "yes" : "no"); free(again);
    if (again_ && adf && g->ndisks > 1) { lg("left with disk %d in the first drive (0: not known)", disk_in_drive(g->ndisks) + 1); log_disks(); }
    if (again_ && !resume) log_settings(cfg);
    if (adf) keep_disks(g);
    char *said = adf ? 0 : game_output(); if (said) lg("WHDLoad said: %s", said);
    if (said && *said) tell("WHDLoad: %.150s", said);
    else if (!ok && !again_ && (pid < 0 || (st & 127) || st >> 8 > 1)) tell("The game did not start or stopped with an error (code %d)", st & 127 ? 128 + (st & 127) : st >> 8);
    free(said); free(cfg); save_log();
}

/* ---------- main ---------- */
static int letter(int i) { int c = toupper((unsigned char)*games[i]->name); return c < 'A' || c > 'Z' ? '#' : c; }
static int jump(int sel, int dir) {
    int l = letter(sel), i = sel; if (!ngames) return 0;
    while (i >= 0 && i < ngames && letter(i) == l) i += dir;
    if (i < 0) return 0;
    if (i >= ngames) return ngames - 1;
    if (dir < 0) { l = letter(i); while (i > 0 && letter(i - 1) == l) i--; }
    return i;
}
static void set_theme(int n) {                               /* 0 to 4: a background, 5 to 7: a look with its own */
    int was = look; if (n == theme_now()) return;
    look = n < THEMES ? STANDARD : n - THEMES + 1; if (!look) theme = n;
    if (look != was) { load_amiga(); forget_glyphs(); for (int i = 0; i < nall; i++) { forget(&all[i]->pic); forget(&all[i]->tile); } }     /* everything that was drawn before goes */
    make_back();
}
int main(int argc, char **argv) {
    for (int i = 1; i + 1 < argc; i += 2) { if (!strcmp(argv[i], "--here")) here = argv[i + 1]; if (!strcmp(argv[i], "--mnt")) mnt = argv[i + 1]; if (!strcmp(argv[i], "--menu")) menupid = atoi(argv[i + 1]); if (!strcmp(argv[i], "--snap")) snap = argv[i + 1]; }
    menu_view(); SDL_SetHint(SDL_HINT_NO_SIGNAL_HANDLERS, "1"); SDL_Init(SDL_INIT_TIMER);
    for (int i = 0; i < 2; i++) {
        char *p = fmt("%s/%s.ttf", here, i ? "bold" : "text"), *d = readfile(p, 4 << 20, 0);
        if (!d || !stbtt_InitFont(&font[i], (uint8_t *)d, 0)) { lg("font missing: %s", p); return 1; }
        free(p);
    }
    lg("Amiga Game Manager %s", VERSION); make_back(); if (!video_open()) return 1;
    lg("screen %d x %d", glw, glh);
    { char l[300]; FILE *f = fopen("/proc/version", "r"); if (f) { if (fgets(l, sizeof l, f)) lg("%.*s", (int)strcspn(l, "("), l); fclose(f); }
      if ((f = fopen("/proc/mounts", "r"))) { while (fgets(l, sizeof l, f)) if (strstr(l, mnt)) lg("mounted: %.*s", (int)strcspn(l, "\n"), l); fclose(f); } }
    save_log();
    memcpy(px, back, W * H * 4); centred(1, 52, 270, 0xffffffff, "Amiga Game Manager"); centred(0, 28, 350, 0xffffd166, "Looking for games"); centred(0, 22, 660, 0xffa9b5cb, "Version " VERSION); show();
    find_doors(); whole_stick(); if (!starter_back()) lg("the starter could not be put back");
    find_games(); load_choices(); load_settings(); all_saves(); if (look) { load_amiga(); forget_glyphs(); } if (theme || look) make_back(); set_filter(ALL, 0); save_log();
    bykeys = 1; for (int i = 0; i < 8; i++) if (pads[i] || joys[i]) bykeys = 0;
    uint32_t pressed = 0;                                    /* since when A is down in the list */
    int sel = 0, held = 0, quit = 0, dirty = 1, rest = 0; float pos = 0, top = 0; uint32_t next = 0, calm = 0, last = SDL_GetTicks();
    const char *keys = getenv("CAR_KEYS"); uint32_t keyat = SDL_GetTicks() + 500;
    while (!quit) {
        int act = 0; SDL_Event e;                            /* l r U D: move, u d: letter, [ ]: tab, p: play, f: favourite, t: types of games, /: search, w: next view, b: themes, v: saved games, o: settings of the game, c: back, h: go on with the paused game, ?: help, q: menu */
        while (SDL_PollEvent(&e)) {
            if (e.type == SDL_QUIT) quit = 1;
            { int k = e.type == SDL_KEYDOWN ? 1 : e.type == SDL_CONTROLLERBUTTONDOWN || e.type == SDL_JOYBUTTONDOWN || (e.type == SDL_CONTROLLERAXISMOTION && abs(e.caxis.value) > 16000) || (e.type == SDL_JOYAXISMOTION && abs(e.jaxis.value) > 16000) ? 0 : bykeys;
              if (k != bykeys) { bykeys = k; dirty = 1; } }
            /* in the list, A and Enter play when they are let go, because holding them opens the settings */
            { int down = e.type == SDL_CONTROLLERBUTTONDOWN ? e.cbutton.button == SDL_CONTROLLER_BUTTON_A : e.type == SDL_JOYBUTTONDOWN ? !SDL_GameControllerFromInstanceID(e.jbutton.which) : e.type == SDL_KEYDOWN && (e.key.keysym.sym == SDLK_RETURN || e.key.keysym.sym == SDLK_KP_ENTER || e.key.keysym.sym == SDLK_SPACE);
              int up = e.type == SDL_CONTROLLERBUTTONUP ? e.cbutton.button == SDL_CONTROLLER_BUTTON_A : e.type == SDL_JOYBUTTONUP ? !SDL_GameControllerFromInstanceID(e.jbutton.which) : e.type == SDL_KEYUP && (e.key.keysym.sym == SDLK_RETURN || e.key.keysym.sym == SDLK_KP_ENTER || e.key.keysym.sym == SDLK_SPACE);
              if (down && e.type == SDL_KEYDOWN && e.key.repeat) continue;
              if (down && ((!page && !panel && ngames) || (page == 5 && inlist && !(e.type == SDL_KEYDOWN && e.key.keysym.sym == SDLK_SPACE)))) { pressed = SDL_GetTicks() | 1; held = 0; continue; }
              if (up && pressed) { pressed = 0; act = 'p'; continue; } }
            if (e.type == SDL_KEYDOWN) {
                int k = e.key.keysym.sym, digit = k >= SDLK_KP_1 && k <= SDLK_KP_9 ? '1' + k - SDLK_KP_1 : k == SDLK_KP_0 ? '0' : k >= '0' && k <= '9' ? k : 0;
                if (page == 5) {                             /* typing goes straight in, so that fast typing loses nothing */
                    if (k == SDLK_BACKSPACE || k == SDLK_DELETE) { typed = 1; ask_delete(); dirty = 1; continue; }
                    if ((k >= 'a' && k <= 'z') || digit || k == SDLK_SPACE) { if (!e.key.repeat) { typed = 1; ask_add(digit ? digit : toupper(k)); dirty = 1; } continue; }
                }
                if (k == SDLK_LEFT) act = 'l'; else if (k == SDLK_RIGHT) act = 'r';
                else if (k == SDLK_UP) act = 'U'; else if (k == SDLK_DOWN) act = 'D';
                else if (e.key.repeat) ;
                else if (k == SDLK_PAGEUP) act = 'u'; else if (k == SDLK_PAGEDOWN) act = 'd'; else if (k == SDLK_F8) act = 'w'; else if (k == SDLK_F9) act = '/'; else if (k == SDLK_F10 || k == SDLK_HELP) act = '?'; else if (k == SDLK_F7) act = 'v';
                else if (k == SDLK_RETURN || k == SDLK_KP_ENTER || k == SDLK_SPACE) act = 'p'; else if (k == SDLK_ESCAPE) act = 'q';
                else if (k == SDLK_F1) act = 'f'; else if (k == SDLK_F2) act = '/'; else if (k == SDLK_TAB) act = e.key.keysym.mod & KMOD_SHIFT ? '[' : ']'; else if (k == SDLK_F3) act = 'o'; else if (k == SDLK_F5) act = 'b'; else if (k == SDLK_F6 || k == SDLK_HOME) act = 'h';
                else if (k >= 'a' && k <= 'z' && !panel && !page) { for (int i = 0; i < ngames; i++) if (letter(i) == toupper(k)) { sel = i; break; } dirty = 1; }
            }
            if (e.type == SDL_CONTROLLERBUTTONDOWN) switch (e.cbutton.button) {
                case SDL_CONTROLLER_BUTTON_DPAD_LEFT: held = 'l'; act = 'l'; next = SDL_GetTicks() + 400; break;
                case SDL_CONTROLLER_BUTTON_DPAD_RIGHT: held = 'r'; act = 'r'; next = SDL_GetTicks() + 400; break;
                case SDL_CONTROLLER_BUTTON_LEFTSHOULDER: act = '['; break;
                case SDL_CONTROLLER_BUTTON_DPAD_UP: held = act = 'U'; next = SDL_GetTicks() + 400; break;
                case SDL_CONTROLLER_BUTTON_B: act = 'c'; break;
                case SDL_CONTROLLER_BUTTON_RIGHTSHOULDER: act = ']'; break;
                case SDL_CONTROLLER_BUTTON_DPAD_DOWN: held = act = 'D'; next = SDL_GetTicks() + 400; break;
                case SDL_CONTROLLER_BUTTON_A: act = 'p'; break;
                case SDL_CONTROLLER_BUTTON_Y: act = 'f'; break;
                case SDL_CONTROLLER_BUTTON_X: act = '/'; break;
                case SDL_CONTROLLER_BUTTON_START: case SDL_CONTROLLER_BUTTON_GUIDE: act = paused ? 'h' : page || panel ? 'c' : 'q'; break;
                case SDL_CONTROLLER_BUTTON_BACK: act = 'q'; break;      /* THEGamepad: MENU is Back and HOME is Start */
            }
            if (e.type == SDL_CONTROLLERBUTTONUP && e.cbutton.button >= SDL_CONTROLLER_BUTTON_DPAD_UP && e.cbutton.button <= SDL_CONTROLLER_BUTTON_DPAD_RIGHT) held = 0;
            if ((e.type == SDL_CONTROLLERAXISMOTION && e.caxis.axis == SDL_CONTROLLER_AXIS_LEFTX) || (e.type == SDL_JOYAXISMOTION && e.jaxis.axis == 0 && e.jaxis.which >= 0 && !SDL_GameControllerFromInstanceID(e.jaxis.which))) {
                int v = e.type == SDL_JOYAXISMOTION ? e.jaxis.value : e.caxis.value, h = v < -16000 ? 'l' : v > 16000 ? 'r' : 0;
                static int was; if (h != was) { was = held = h; if (h) act = h; next = SDL_GetTicks() + 400; }
            }
            if ((e.type == SDL_CONTROLLERAXISMOTION && e.caxis.axis == SDL_CONTROLLER_AXIS_LEFTY) || (e.type == SDL_JOYAXISMOTION && e.jaxis.axis == 1 && !SDL_GameControllerFromInstanceID(e.jaxis.which))) {
                static int was; int v = e.type == SDL_JOYAXISMOTION ? e.jaxis.value : e.caxis.value, h = v < -16000 ? 'U' : v > 16000 ? 'D' : 0; if (h != was) { was = held = h; if (h) act = h; next = SDL_GetTicks() + 400; }
            }
            if (e.type == SDL_JOYBUTTONDOWN && !SDL_GameControllerFromInstanceID(e.jbutton.which)) act = 'p';
            if (e.type == SDL_JOYDEVICEADDED || e.type == SDL_JOYDEVICEREMOVED) { static int n = -1; if (SDL_NumJoysticks() != n) { n = SDL_NumJoysticks(); open_pads(); } }
        }
        uint32_t now = SDL_GetTicks();
        if (now < calm) act = held = pressed = 0;                      /* buttons still down from the game do nothing here */
        if (held && now > next) { act = held; next = now + 90; }
        if (act) pressed = 0; else if (pressed && (int)(now - pressed) > 600) { pressed = 0; act = 'o'; }
        if (keys && now > keyat) { if (!*keys) break; act = *keys++; keyat = now + 700; }   /* tests only */
        static int stays; if (stays && act) stays = msg_until = 0;                 /* this message stays until the next button */
        int back_ = 0, start = 0; Game *cur = ngames ? games[sel] : 0; static int sure; static uint32_t sureat;      /* start: 1 from the beginning, 2 go on. sure: what to do when pressed again */
        if (!page) inmenu = 0;
        if (act == 'v' && page) act = 'D';
        if (!page && !panel) { if (act == 'c') { act = 'v'; held = 0; } if (view == ROW) act = act == 'U' ? 'u' : act == 'D' ? 'd' : act; if (view == LIST) act = act == 'l' ? 'u' : act == 'r' ? 'd' : act; if (cur) { rest = act || held ? 0 : rest + 1; } }
        #define AGAIN(what) (sure == (what) && now - sureat < 6000 ? (sure = 0, 1) : (sure = (what), sureat = now, 0))
        /* why a game doesn't start at this press. 0: it can. The second press only counts for the game that was asked about */
        static const Game *asked;
        #define NOT_YET(g) (only_installer(g) ? (lg("only an installer: %s", (g)->path), tell("This can't start: the file is only an installer, without the game in it"), msg_until += 3600000, stays = 1) : \
            paused && !kept && (asked == (g) || (asked = (g), sure = 0, 1)) && !AGAIN(300) ? (tell(paused == (g) ? "HOME or F6 resumes it. Press again to start from the beginning" : "This drops the paused game, which is not saved. Press again to do it"), 1) : 0)
        if (page == 3 && act && act != 'h') {                /* the types: OK takes the choice and closes */
            if (act == 'p') { kind = korder[fat]; sel = set_filter(filter, cur); pos = sel; top = first_tile(sel); page = 0; }
            else if (act == '/') open_search(); else if (act == 't' || act == 'c' || act == 'q') page = inmenu; else types_move(act);
            act = ' ';
        } else if (page == 4 && act) {                       /* the themes: each one shows at once, OK keeps it */
            int n = THEMES + LOOKS - 1, at = theme_now();
            if (act == 'U') set_theme((at + n - 1) % n);
            else if (act == 'D' || act == 'b') set_theme((at + 1) % n);
            else if (act == 'p') { page = 0; if (at != theme_was && !save_choice("|dusk|grid|copper|plasma|disks|boing|workbench|standard|blue|grey|demo|", look ? looks[look] : themes[theme], "*")) tell("The theme could not be saved on the stick"); }
            else if (act == 'c' || act == 'q' || act == 'h') { page = act == 'h' ? 0 : inmenu; set_theme(theme_was); }
            if (act != 'h') act = ' ';
        } else if (page == 5 && act && act != 'h') {         /* the search */
            int go = act == 't' || act == '/' || (act == 'p' && !inlist && (typed || search_press())), then = ' ';
            if (inlist && act != 'p') sure = 0, msg_until = 0;
            if (inlist && act == 'p' && NOT_YET(found[lat])) ;       /* asked or said here, with the results still open */
            else if (inlist && (go || act == 'p' || act == 'o')) {        /* the games of this search, with this one chosen. A plays it, holding A opens its settings */
                page = 0; strcpy(query, ask); kind = ANY; sel = set_filter(ALL, found[lat]); if (!go) then = act;
                if (act == 'p') asked = found[lat], sure = 300, sureat = now;    /* answered already, so not asked once more below */
            } else if (inlist && (act == 'c' || act == 'q')) inlist = 0;
            else if (act == 'f') { if (!inlist) ask_delete(); }
            else if (act == 'c' || act == 'q' || (go && !asklen)) { page = 0; if (*query) { *query = 0; sel = set_filter(filter, cur); } }
            else if (go && !nfound) tell("No game has this in its name. Delete a letter or try another word");
            else if (go) { page = 0; strcpy(query, ask); kind = ANY; sel = set_filter(ALL, 0); }
            else search_move(act);
            if (!page) { msg_until = 0; pos = sel; top = first_tile(sel); rest = 0; }
            if (then == 'o') open_settings(5);               /* Back returns to the search */
            act = then == 'p' ? 'p' : ' ';
        } else if (page == 6 && act && act != 'h') {         /* the settings of the game */
            if (act != 'f') sure = 0;
            if (act == 'c' || act == 'q' || act == 'o' || !cur) { page = inmenu; msg_until = 0; }
            else if (act == 'U' || act == 'D') {
                int from = tab_at[settab], n = tab_at[settab + 1] - from; msg_until = 0;
                do setat = from + (setat - from + (act == 'U' ? n - 1 : 1)) % n; while (!set_shows(setat, cur));
            } else if (act == '[' || act == ']') { settab = (settab + (act == '[' ? TABS - 1 : 1)) % TABS; setat = tab_at[settab]; msg_until = 0; }
            else if (act == 'f' && has_settings(cur)) { if (AGAIN(500)) normal_settings(cur); else tell("This takes back every change for this game. Press again to do it"); }
            else if (act == 'p' || act == 'l' || act == 'r') { change_setting(cur, setat, act == 'l'); msg_until = 0; }
            act = ' ';
        } else if (page && act && act != 'h') {                     /* the menu or the help page is open */
            int item[M_ALL], n = menu_items(item, cur), on = page == 1 ? item[menuat] : -1, pick = act == 'p' ? on : -1, go = act == 'l' ? -1 : act == 'r' || act == 'p' ? 1 : 0;
            if (act != 'p') sure = 0, msg_until = 0;
            if (page == 2) page = act == '?' ? 0 : inmenu;
            else if (act == 'q' || act == 'c') page = 0;
            else if (act == '?') page = 2, inmenu = 1;
            else if (act == '/') open_search();
            else if (act == 'U') menuat = (menuat + n - 1) % n;
            else if (act == 'D') menuat = (menuat + 1) % n;
            else if (act == 'o' && cur) open_settings(1);
            act = act == 'w' ? act : ' ';                    /* F8 works in the menu too */
            if (go && menu_changes(on)) { act = 'w'; back_ = go < 0; }
            else if (pick == M_RESUME) act = 'h';
            else if (pick == M_SETTINGS) open_settings(1);
            else if (pick == M_TYPE) inmenu = 1, act = 't';
            else if (pick == M_HELP) page = 2, inmenu = 1;
            else if (pick == M_THEME) page = 4, inmenu = 1, theme_was = theme_now();
            else if (pick >= 0) {
                if (paused && !kept && !AGAIN(400 + pick)) tell("The paused game is not saved and will be lost. Press again to do it");
                else if (pick == M_LEAVE) quit = 1;
                else {
                    stick_open(); int by = own_workbench() ? 3 : make_way_mounted() ? 1 : make_way_renamed() ? 2 : 0;
                    if (!by) { tell("The stick could not be changed for this. See log.txt"); goto done; }
                    const char *const how[] = { "Next, in the THEA1200's menu:", "choose Switch to Workbench mode, or Start Workbench.", by == 3 ? "It starts your own Workbench, which is on this stick." : "The first time, the THEA1200 copies its Workbench to this stick.",
                        by == 1 ? "The launcher is back after you switch the THEA1200 off and on," : "To get the launcher back, open Media Access", by == 1 ? "or when you open Media Access and choose Amiga Game Manager." : "and choose Amiga Game Manager." };
                    memcpy(px, back, W * H * 4); panel_box(150, 170, W - 300, 370); centred(1, 38, 200, 0xffffffff, "Making way for Workbench");
                    for (int i = 0; i < 5; i++) centred(i == 1, 26, 280 + i * 50 - (i == 4) * 12, i == 1 ? 0xffffc04d : 0xffe4e9f4, how[i]);
                    show(); SDL_Delay(getenv("CAR_KEYS") ? 100 : 9000); quit = 1;
                    done: ;
                }
            }
        } else if (act == 'q' && !panel) { page = 1; menuat = 0; act = ' '; }
        else if (act == 'o' && !panel && cur) { open_settings(0); act = ' '; }
        else if (act == '/' && !panel) { open_search(); act = ' '; }
        else if (act == '?' && !panel) { page = 2; act = ' '; }
        else if (act == 'b' && !panel) { page = 4; theme_was = theme_now(); act = ' '; }
        if (unsaved && (page != 6 || quit || (int)(now - unsavedat) > 800)) keep_settings();
        if (quit) break;
        if (panel) {                                         /* the row of saved games is open */
            if (act == 'U') act = 'c';
            int full = cur->saves >> slot & 1, mine = paused == cur, save = 0;
            if (act == 'l' && slot > 0) slot--;
            if (act == 'r' && slot < SLOTS - 1) slot++;
            if (act == 'c' || act == 'q') panel = 0;
            if (act == 'l' || act == 'r' || act == 'c' || act == 'q') { sure = 0; msg_until = 0; }
            if (act == 'p' && !full && mine) save = 1;
            else if (act == 'p' && full) {
                if (paused && !kept && !AGAIN(100 + slot)) tell("This drops the paused game, which is not saved. Press again to do it");
                else if (load_slot(cur, slot)) start = 2; else tell("This saved game could not be read");
            } else if (act == 'p') tell("Nothing saved here. Play the game, press HOME, then save it here");
            if (act == 'f' && mine) { if (!full || AGAIN(200 + slot)) save = 1; else tell("Press again to save over slot %d", slot + 1); }
            else if (act == 'f') tell("Only a game that is paused can be saved");
            if (save) {
                draw(pos, top, sel); box(px, W, 440, 330, 400, 70, 16, 0xff0b1020); centred(1, 30, 345, 0xffffffff, "Saving"); show();
                if (save_slot(cur, slot)) { kept = 1; memcpy(slotpic[slot], pausedpic, sizeof pausedpic); tell("Saved in slot %d. HOME resumes the game", slot + 1); } else tell("The game could not be saved. Is the stick full?");
            }
            if (act != 'h') act = act ? ' ' : 0;
        } else if (act == 'v' && cur) { open_panel(cur); msg_until = 0; }
        if (act == 'h' && paused) { if (page == 5) look_for(query); panel = page = 0; start = 2; if (cur != paused) { int i = 0; while (i < ngames && games[i] != paused) i++; if (i == ngames) *query = 0, kind = ANY, i = set_filter(ALL, paused); sel = i; pos = i; } }
        if (ngames) {
            int step = view == LIST ? act == 'U' ? -1 : act == 'D' ? 1 : 0
                : act == 'l' ? -1 : act == 'r' ? 1 : view == TILES && act == 'U' ? sel >= COLS ? -COLS : 0 : view == TILES && act == 'D' ? sel / COLS < (ngames - 1) / COLS ? COLS : 0 : 0;
            sel += step; if (sel < 0) sel = 0; if (sel >= ngames) sel = ngames - 1;
        }
        if (act == 'u') sel = jump(sel, -1);
        if (act == 'd') sel = jump(sel, 1);
        if (act == '[' || act == ']') {                      /* the tabs at the top; an empty one doesn't lose the place */
            static Game *was; if (cur) was = cur;
            sel = set_filter((filter + (act == ']' ? 1 : FILTERS - 1)) % FILTERS, was); pos = sel; top = first_tile(sel); rest = 0;
        }
        if (act == 't') {
            if (read_notes(150)) { memcpy(px, back, W * H * 4); centred(1, 40, 320, 0xffffffff, "Looking at the types of games"); show(); read_notes(0); }
            open_types();
        }
        if (act == 'w') {
            view = (view + (back_ ? VIEWS - 1 : 1)) % VIEWS;
            pos = sel; top = first_tile(sel); rest = 0;
            if (!save_choice("|carousel|tiles|list|", views[view], "*")) tell("The view could not be saved on the stick");
        }
        if (act == 'f' && ngames) {
            Game *g = games[sel]; g->fav = !g->fav;
            if (!save_choice("|favourite|", g->fav ? "favourite" : 0, g->file)) tell("The favourites could not be saved on the stick");
            if (filter == FAVOURITES) { int s = sel; set_filter(FAVOURITES, 0); sel = s < ngames ? s : ngames ? ngames - 1 : 0; pos = sel; }
        }
        if (act == 'p' && ngames) {
            if (!NOT_YET(games[sel])) start = 1;
        }
        if (start) {
            sure = 0; panel = 0; pos = sel; if (!games[sel]->pic) picture(games[sel]);
            loading(games[sel], start == 2); show(); SDL_Delay(start == 2 ? 1000 : told ? 2000 : 6000);
            if (!told && start == 1) { told = 1; if (!save_choice("|black-screen-told|", "black-screen-told", "*")) lg("the stick can't remember that the black screen message was shown"); }
            play(games[sel], start == 2); if (told) told = 2;
            held = 0; calm = SDL_GetTicks() + 1000; last = now = SDL_GetTicks(); dirty = 1;
            if (paused) tell("Paused. Press HOME to resume, or B to save it");
        }
        /* pictures: make one per frame, nearest first; forget the far ones. Reading waits while the list runs. */
        Game *want = 0; int cards = view == ROW || panel, high = first_tile(sel) * COLS; if (ngames && games[sel]->nfo && !games[sel]->info) { read_note(games[sel]); dirty = 1; }
        if (page == 5) cards = 0;                              /* nothing of the games shows behind the search */
        for (int k = 0; cards && k < 6 && !want; k++) for (int s = -1; s <= 1; s += 2) { int i = sel + s * k; if (i >= 0 && i < ngames && !games[i]->pic) { want = games[i]; break; } }
        if (view != ROW && ngames && !panel && page != 5 && rest > 8 && !games[sel]->pic) want = games[sel];
        if (want) { picture(want); dirty = 1; }
        else if (ngames && !panel && page != 5 && rest > 8 && load_shot(games[sel])) { want = games[sel]; dirty = 1; }
        else if (view == TILES && !panel && page != 5 && ngames) {
            if (!games[sel]->tile) want = games[sel];
            for (int i = high; i < high + TILEROWS * COLS && i < ngames && !want; i++) if (!games[i]->tile) want = games[i];
            for (int i = high - COLS; i < high + (TILEROWS + 1) * COLS && i < ngames && !want; i++) if (i >= 0 && !games[i]->tile) want = games[i];
            if (want) { make_tile(want); dirty = 1; }
        }
        for (int i = 0; i < ngames; i++) {
            if (games[i]->pic && abs(i - sel) > KEEP && SDL_fabsf(i - pos) > KEEP) forget(&games[i]->pic);
            if (games[i]->tile && (view != TILES || i < high - 4 * COLS || i >= high + 7 * COLS)) forget(&games[i]->tile);
        }
        if (!want && !held && nread < nall) { read_notes(8); if (nread == nall) { lg("%d types of games", nkinds); dirty = 1; } }
        float dt = (now - last) / 1000.0f; last = now; if (dt > 0.1f) dt = 0.1f;
        if (SDL_fabsf(sel - pos) > 7) pos = sel + (pos < sel ? -7 : 7);
        float goal = first_tile(sel); if (SDL_fabsf(goal - top) > 2) top = goal + (top < goal ? -2 : 2);
        if (view != ROW && !panel) pos = sel;                /* only the cards glide sideways */
        int moving = pos != sel || (view == TILES && top != goal);
        if (moving) { float t = dt * 9; pos += (sel - pos) * (t > 1 ? 1 : t); if (SDL_fabsf(sel - pos) < 0.004f) pos = sel; top += (goal - top) * (t > 1 ? 1 : t); if (SDL_fabsf(goal - top) < 0.004f) top = goal; }
        static int hadmsg; int hasmsg = msg_until > now;
        if (moving || act || dirty || hasmsg != hadmsg) { if (page == 5) draw_search(); else draw(pos, top, sel); if (page == 1) draw_menu(ngames ? games[sel] : 0); else if (page == 3) draw_types(); else if (page == 4) draw_themes(); else if (page == 6) draw_settings(games[sel]); else if (page == 2) draw_help(); show(); dirty = 0; if (!mali) SDL_Delay(8); } else SDL_Delay(want ? 1 : 15);
        hadmsg = hasmsg;
        if (!moving && !act && now - stick_used > 1500 && now >= stick_used) stick_close();
    }
    if (keys) lg("at %d of %d, view %s, tab %d", sel + 1, ngames, views[view], filter);      /* tests only */
    stick_open(); video_close(); lg("bye"); SDL_Quit(); return 0;       /* the THEA1200's own menu gets the stick as it was */
}
