// Looks at the games on the stick and adds a cover, the release date and a short description for each.
// Source: LaunchBox Games Database (gamesdb.launchbox-app.com). Kept to C# 5, so that Windows' own PowerShell can build it.
using System;
using System.Collections.Generic;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Drawing.Imaging;
using System.Globalization;
using System.IO;
using System.IO.Compression;
using System.Linq;
using System.Net;
using System.Text;
using System.Text.RegularExpressions;
using System.Threading;
using System.Xml;

public static class GameDetails
{
    const string Site = "https://gamesdb.launchbox-app.com/Metadata.zip", Pictures = "https://images.launchbox-app.com/";
    const int MaxW = 500, MaxH = 650;

    class Entry
    {
        public string Name, Platform, Overview, Year, Date, Maker, Genre; public int Votes;
        public List<string> Other = new List<string>(); public List<string[]> Pics = new List<string[]>();
    }

    // ---------- names ----------
    static readonly string[] Roman = { "ii", "iii", "iv", "v", "vi", "vii", "viii", "ix" };
    static readonly HashSet<string> Small = new HashSet<string> { "the", "a", "an", "and", "le", "la", "les" };
    static readonly HashSet<string> Versions = new HashSet<string> { "aga", "ntsc", "pal", "cd", "cd32", "cdtv", "ecs", "ocs", "files", "image", "alt", "demo", "preview", "enhanced", "fr", "de", "it", "es", "pl" };

    public static string Key(string s)
    {
        var b = new StringBuilder();
        foreach (char c in s.Normalize(NormalizationForm.FormKD))
            if (CharUnicodeInfo.GetUnicodeCategory(c) != UnicodeCategory.NonSpacingMark) b.Append(char.ToLowerInvariant(c));
        s = Regex.Replace(b.ToString(), @"\(.*?\)|\[.*?\]", " ").Replace("'", "").Replace("\u2019", "");
        b.Length = 0;
        foreach (Match m in Regex.Matches(s, "[a-z]+|[0-9]+"))
        {
            if (Small.Contains(m.Value)) continue;
            int r = Array.IndexOf(Roman, m.Value); b.Append(r < 0 ? m.Value : (r + 2).ToString());
        }
        return b.ToString();
    }
    static string Words(string stem) { return Regex.Replace(stem, "(?<=[a-z0-9])(?=[A-Z])|(?<=[A-Za-z])(?=[0-9])", " ").Replace('_', ' '); }

    // the ways a game may be called, best first
    static List<string> Names(string file, string listed)
    {
        string stem = Regex.Split(file, @"[_ ][vV][0-9]")[0]; List<string> r = new List<string>(), last = new List<string>();
        foreach (string n in new[] { listed, Words(stem) })
        {
            if (string.IsNullOrEmpty(n)) continue;
            r.Add(n);
            string s = Regex.Replace(n, @"\(.*?\)|\[.*?\]", " ").Trim(), t = Regex.Replace(s, @"(\s+MT\s*32|\s+[0-9]+\s*Disk)$", "", RegexOptions.IgnoreCase);
            for (; ; ) { int i = t.LastIndexOf(' '); if (i < 1 || !Versions.Contains(t.Substring(i + 1).ToLowerInvariant())) break; t = t.Substring(0, i).TrimEnd(); }
            if (t != s) r.Add(t);
            int amp = t.IndexOf('&'); if (amp > 3) last.Add(t.Substring(0, amp));       // "Falcon & Mission Disks"
        }
        return r.Concat(last).Where(x => Key(x).Length > 0).ToList();
    }

    class Index
    {
        readonly Dictionary<string, List<Entry>> full = new Dictionary<string, List<Entry>>(), start = new Dictionary<string, List<Entry>>();
        static void Add(Dictionary<string, List<Entry>> d, string k, Entry e)
        {
            if (k.Length == 0) return;
            List<Entry> l; if (!d.TryGetValue(k, out l)) d[k] = l = new List<Entry>();
            if (!l.Contains(e)) l.Add(e);
        }
        public Index(IEnumerable<Entry> all)
        {
            foreach (Entry e in all) foreach (string n in new[] { e.Name }.Concat(e.Other))
            {
                Add(full, Key(n), e);
                string s = Regex.Split(n, ": | - |/")[0]; if (s != n && Key(s).Length > 3) Add(start, Key(s), e);
                s = Regex.Replace(n, "^(Sid Meier's|Disney's) ", ""); if (s != n) Add(start, Key(s), e);
            }
        }
        public Entry Find(string file, string listed)
        {
            List<string> keys = Names(file, listed).Select(Key).Distinct().ToList(); List<Entry> l;
            string p = Regex.IsMatch(file, "_CD32|CD32$") ? "Commodore Amiga CD32" : Regex.IsMatch(file, "_CDTV|CDTV$") ? "Commodore CDTV" : "Commodore Amiga";
            foreach (var d in new[] { full, start }) foreach (string k in keys) if (d.TryGetValue(k, out l)) return Best(l, p);
            // last try: only one title begins with this name ("Captain Planet" and the Planeteers)
            foreach (string k in keys) if (k.Length >= 8 && !char.IsDigit(k[k.Length - 1]))
            {
                var hit = full.Where(x => x.Key.StartsWith(k, StringComparison.Ordinal) && !char.IsDigit(x.Key[k.Length])).ToList();
                if (hit.Count == 1) return Best(hit[0].Value, p);
            }
            return null;
        }
        static Entry Best(List<Entry> l, string platform)
        {
            return l.OrderByDescending(e => Picture(e) != null || e.Overview != null).ThenByDescending(e => e.Platform == platform)
                    .ThenByDescending(e => e.Platform == "Commodore Amiga").ThenByDescending(e => e.Votes).First();
        }
    }

    // ---------- the database ----------
    static List<Entry> Load(string zip)
    {
        var all = new Dictionary<string, Entry>(); var f = new Dictionary<string, string>();
        using (var z = ZipFile.OpenRead(zip)) using (var s = z.GetEntry("Metadata.xml").Open())
        using (var x = XmlReader.Create(s, new XmlReaderSettings { IgnoreWhitespace = true, IgnoreComments = true, CheckCharacters = false }))
        {
            x.MoveToContent(); x.Read();                                     // each child of the root is one small record
            while (!x.EOF)
            {
                if (x.NodeType != XmlNodeType.Element) { x.Read(); continue; }
                string kind = x.Name; if (kind != "Game" && kind != "GameAlternateName" && kind != "GameImage") { x.Skip(); continue; }
                f.Clear(); if (x.IsEmptyElement) { x.Read(); continue; }
                x.Read(); while (x.NodeType == XmlNodeType.Element) { string n = x.Name; f[n] = x.ReadElementContentAsString(); }
                x.Read();
                string id = Get(f, "DatabaseID"); Entry e; if (id == null) continue;
                if (kind == "Game")
                {
                    string p = Get(f, "Platform"); if (p != "Commodore Amiga" && p != "Commodore Amiga CD32" && p != "Commodore CDTV") continue;
                    int votes; int.TryParse(Get(f, "CommunityRatingCount"), out votes);
                    all[id] = new Entry { Name = Get(f, "Name") ?? "", Platform = p, Overview = Get(f, "Overview"), Year = Get(f, "ReleaseYear"), Date = Get(f, "ReleaseDate"),
                        Maker = Get(f, "Publisher") ?? Get(f, "Developer"), Genre = Get(f, "Genres"), Votes = votes };
                }
                else if (all.TryGetValue(id, out e))
                {
                    if (kind == "GameImage") e.Pics.Add(new[] { Get(f, "Type") ?? "", Get(f, "Region") ?? "", Get(f, "FileName") ?? "" });
                    else if (Get(f, "AlternateName") != null) e.Other.Add(f["AlternateName"]);
                }
            }
        }
        return all.Values.ToList();
    }
    static string Get(Dictionary<string, string> d, string k) { string v; return d.TryGetValue(k, out v) && v.Trim().Length > 0 ? v.Trim() : null; }

    static readonly string[] Kinds = { "Box - Front", "Box - Front - Reconstructed", "Fanart - Box - Front", "Screenshot - Game Title", "Screenshot - Gameplay" };
    static readonly string[] Regions = { "United Kingdom", "Europe", "World", "", "North America", "United States" };
    static string Picture(Entry e)
    {
        string best = null; int score = int.MaxValue;
        foreach (string[] p in e.Pics)
        {
            int k = Array.IndexOf(Kinds, p[0]), r = Array.IndexOf(Regions, p[1]); if (k < 0 || !Regex.IsMatch(p[2], @"^[\w.\-]+\.(jpg|jpeg|png)$", RegexOptions.IgnoreCase)) continue;
            int s = k * 10 + (r < 0 ? 9 : r); if (s < score) { score = s; best = p[2]; }
        }
        return best;
    }
    static string When(Entry e)
    {
        DateTime d; if (e.Date == null || !DateTime.TryParse(e.Date.Substring(0, Math.Min(10, e.Date.Length)), CultureInfo.InvariantCulture, DateTimeStyles.None, out d)) return e.Year;
        if (e.Year != null && e.Year != d.Year.ToString()) return e.Year;
        return d.Day == 1 && d.Month == 1 ? d.Year.ToString() : d.ToString("d MMMM yyyy", CultureInfo.InvariantCulture);   // 1 January means "only the year is known"
    }
    static string Brief(string s)
    {
        if (s == null) return "";
        s = Regex.Replace(s, @"\s+", " ").Trim(); string o = "";
        foreach (string t in Regex.Split(s, @"(?<=[.!?][""')]?) (?=[A-Z0-9""'])")) { if (o.Length > 0 && o.Length + t.Length > 300) break; o += (o.Length > 0 ? " " : "") + t; }
        if (o.Length > 320) { int i = o.LastIndexOf(' ', 310); o = o.Substring(0, i > 0 ? i : 310).TrimEnd(',', ';', ' ') + "..."; }
        return o;
    }
    static string Note(Entry e)
    {
        string first = string.Join("  \u00b7  ", new[] { When(e), e.Maker, e.Genre == null ? null : e.Genre.Replace(";", ",") }.Where(x => !string.IsNullOrEmpty(x)));
        return first + "\r\n" + Brief(e.Overview) + "\r\n";
    }

    // ---------- the web and the pictures ----------
    static HttpWebRequest Ask(string url)
    {
        var q = (HttpWebRequest)WebRequest.Create(url); q.UserAgent = "A1200GameLauncher/0.5"; q.Timeout = 30000; q.ReadWriteTimeout = 30000; return q;
    }
    static void Fetch(string url, string to)
    {
        using (var r = Ask(url).GetResponse()) using (var s = r.GetResponseStream()) using (var o = File.Create(to + ".part"))
        {
            var b = new byte[1 << 16]; long got = 0, all = r.ContentLength, told = 0; int n;
            while ((n = s.Read(b, 0, b.Length)) > 0)
            {
                o.Write(b, 0, n); got += n;
                if (got - told > 2 << 20) { told = got; Console.Write("\r  {0} MB of {1} MB   ", got >> 20, all >> 20); }
            }
            if (all > 0 && got != all) throw new IOException("the download stopped early");
        }
        Console.WriteLine(); if (File.Exists(to)) File.Delete(to);
        File.Move(to + ".part", to);
    }
    static byte[] Small_(string name)                                        // the picture, made small enough for the THEA1200 to load quickly
    {
        byte[] raw; using (var r = Ask(Pictures + name).GetResponse()) using (var s = r.GetResponseStream()) using (var m = new MemoryStream()) { s.CopyTo(m); raw = m.ToArray(); }
        using (var m = new MemoryStream(raw)) using (var i = Image.FromStream(m))
        {
            double k = Math.Min(1.0, Math.Min((double)MaxW / i.Width, (double)MaxH / i.Height)); int w = Math.Max(1, (int)(i.Width * k)), h = Math.Max(1, (int)(i.Height * k));
            using (var b = new Bitmap(w, h, PixelFormat.Format24bppRgb)) using (var g = Graphics.FromImage(b)) using (var o = new MemoryStream()) using (var p = new EncoderParameters(1)) using (var a = new ImageAttributes())
            {
                g.Clear(Color.FromArgb(16, 20, 28)); g.InterpolationMode = InterpolationMode.HighQualityBicubic; g.PixelOffsetMode = PixelOffsetMode.HighQuality; a.SetWrapMode(WrapMode.TileFlipXY);
                g.DrawImage(i, new Rectangle(0, 0, w, h), 0, 0, i.Width, i.Height, GraphicsUnit.Pixel, a);
                p.Param[0] = new EncoderParameter(System.Drawing.Imaging.Encoder.Quality, 88L);
                b.Save(o, ImageCodecInfo.GetImageEncoders().First(c => c.MimeType == "image/jpeg"), p); return o.ToArray();
            }
        }
    }
    static void Write(string path, byte[] b) { File.WriteAllBytes(path + ".part", b); File.Move(path + ".part", path); }

    // ---------- the stick ----------
    // "Turrican (Disk 1 of 2)[cr]" is a disk of "Turrican[cr]". The launcher has the same rule.
    static readonly Regex Disk = new Regex(@"^(.+?)[ _.\-]*[(\[]?(?:(?<![A-Za-z])(?i:disk|disc|dsk)|(?<=[a-z])(?:Disk|Disc|Dsk))[ _.\-]*(?:0?[1-9](?![0-9])|[1-9][0-9](?![0-9])|[A-Fa-f](?![A-Za-z0-9]))(?: *(?i:of) *[0-9]+)?[)\]]?(?:\([^)]*\))*(.*)$");
    public static string WithoutDisk(string stem) { Match m = Disk.Match(stem); return m.Success ? m.Groups[1].Value + m.Groups[2].Value : stem; }

    static void Scan(string dir, int depth, bool zips, List<string> found)      // zips: a .zip here holds a floppy
    {
        foreach (string f in Directory.GetFiles(dir)) if ((f.EndsWith(".adf", StringComparison.OrdinalIgnoreCase) || (zips && f.EndsWith(".zip", StringComparison.OrdinalIgnoreCase))) && !Path.GetFileName(f).StartsWith("."))
        {
            string g = Path.Combine(dir, WithoutDisk(Path.GetFileNameWithoutExtension(f)) + ".adf");     // one entry for all disks of a game
            if (!found.Contains(g, StringComparer.OrdinalIgnoreCase)) found.Add(g);
        }
        foreach (string f in Directory.GetFiles(dir)) if (f.EndsWith(".lha", StringComparison.OrdinalIgnoreCase) && !Path.GetFileName(f).StartsWith(".")) found.Add(f);
        if (depth > 0) foreach (string d in Directory.GetDirectories(dir)) if (!Path.GetFileName(d).StartsWith(".")) Scan(d, depth - 1, zips || Path.GetFileName(d).Equals("ADF", StringComparison.OrdinalIgnoreCase), found);
    }
    static readonly string[] PicEnds = { ".jpg", ".png", ".jpeg" };

    public static int Run(string stick, string keep)
    {
        ServicePointManager.SecurityProtocol |= SecurityProtocolType.Tls12; ServicePointManager.DefaultConnectionLimit = 8;
        var games = new List<string>();
        foreach (string d in new[] { "WHDLoad", "ADF", "Games", "Demos", "Programs" }) { string p = Path.Combine(stick, d); if (Directory.Exists(p)) Scan(p, 3, d == "ADF", games); }
        Console.WriteLine("Games on the stick: {0}", games.Count);
        if (games.Count == 0) { Console.WriteLine("Copy some games into the folders WHDLoad (.lha) or ADF (.adf) first, then run this again."); return 1; }

        // nothing that is already there is replaced
        string covers = Path.Combine(stick, "Covers"); Directory.CreateDirectory(covers);
        var have = new HashSet<string>(Directory.GetFiles(covers).Select(Path.GetFileName), StringComparer.OrdinalIgnoreCase);
        var near = new Dictionary<string, HashSet<string>>();
        foreach (string d in games.Select(Path.GetDirectoryName).Distinct()) near[d] = new HashSet<string>(Directory.GetFiles(d).Select(Path.GetFileName), StringComparer.OrdinalIgnoreCase);
        Func<string, string[], bool> has = (g, ends) => ends.Any(e => have.Contains(Path.GetFileNameWithoutExtension(g) + e) || near[Path.GetDirectoryName(g)].Contains(Path.GetFileNameWithoutExtension(g) + e));
        var noPic = games.Where(g => !has(g, PicEnds)).ToList(); var noNote = games.Where(g => !has(g, new[] { ".nfo" })).ToList(); var todo = noPic.Union(noNote).ToList();
        if (todo.Count == 0) { Console.WriteLine("They all have a cover and details already."); return 0; }
        Console.WriteLine("Still without a cover: {0}   without details: {1}", noPic.Count, noNote.Count);

        string zip = Path.Combine(keep, "Metadata.zip"); Directory.CreateDirectory(keep);
        if (!File.Exists(zip) || File.GetLastWriteTime(zip) < DateTime.Now.AddDays(-30))
        {
            Console.WriteLine("Downloading the LaunchBox games database (about 110 MB, kept on this PC for next time)...");
            try { Fetch(Site, zip); File.SetLastWriteTime(zip, DateTime.Now); }
            catch (Exception e) { if (!File.Exists(zip)) { Console.WriteLine("\nThe download failed: {0}\nCheck the internet connection and run this again.", e.Message); return 1; } Console.WriteLine("\nNo newer copy could be downloaded, so the one on this PC is used."); }
        }
        Console.WriteLine("Reading it (under a minute)..."); List<Entry> all;
        try { all = Load(zip); } catch (InvalidDataException) { File.Delete(zip); Console.WriteLine("The downloaded database was damaged and has been removed. Run this again."); return 1; }
        var index = new Index(all);

        var listed = new Dictionary<string, string>(StringComparer.OrdinalIgnoreCase); string db = Path.Combine(stick, "THEA1200", "whdboot", "game-data", "whdload_db.xml");
        if (File.Exists(db)) foreach (Match m in Regex.Matches(File.ReadAllText(db), "<game filename=\"([^\"]+)\"[^>]*>\\s*<name>([^<]*)<")) listed[WebUtility.HtmlDecode(m.Groups[1].Value)] = WebUtility.HtmlDecode(m.Groups[2].Value);

        int notes = 0, pics = 0, failed = 0, row = 0, done = 0; var missing = new List<string>(); var jobs = new Dictionary<string, List<string>>();
        var wantPic = new HashSet<string>(noPic); var wantNote = new HashSet<string>(noNote);
        foreach (string g in todo.OrderBy(x => x, StringComparer.OrdinalIgnoreCase))
        {
            string file = Path.GetFileNameWithoutExtension(g), name; listed.TryGetValue(file, out name);
            Entry e = index.Find(file, name); if (e == null) { missing.Add(file); continue; }
            string target = Path.Combine(covers, file);
            if (wantNote.Contains(g) && !File.Exists(target + ".nfo")) { Write(target + ".nfo", new UTF8Encoding(false).GetBytes(Note(e))); notes++; }
            string p = Picture(e); if (!wantPic.Contains(g)) continue;
            if (p == null) { missing.Add(file + "   (details found, but no picture)"); continue; }
            List<string> l; if (!jobs.TryGetValue(p, out l)) jobs[p] = l = new List<string>();
            if (!l.Contains(target)) l.Add(target);
        }
        Console.WriteLine("Dates and descriptions added: {0}\nDownloading {1} pictures. You can close this window and carry on later.", notes, jobs.Count);
        var queue = new Queue<KeyValuePair<string, List<string>>>(jobs); var gate = new object(); string trouble = null;
        ThreadStart work = delegate
        {
            for (; ; )
            {
                KeyValuePair<string, List<string>> j; lock (gate) { if (queue.Count == 0 || row >= 8) return; j = queue.Dequeue(); }
                Exception bad = null; byte[] b = null;
                for (int t = 0; t < 2 && b == null; t++) try { b = Small_(j.Key); } catch (Exception e) { bad = e; Thread.Sleep(1000); }
                lock (gate)
                {
                    done++;
                    if (b != null) try { foreach (string f in j.Value) { Write(f + ".jpg", b); pics++; } row = 0; } catch (Exception e) { b = null; bad = e; }
                    if (b == null) { failed++; row++; trouble = bad.Message; missing.AddRange(j.Value.Select(f => Path.GetFileName(f) + "   (the picture could not be downloaded or saved; run this again)")); }
                    Console.Write("\r  {0} of {1}   ", done, jobs.Count);
                }
            }
        };
        var threads = Enumerable.Range(0, 4).Select(i => new Thread(work)).ToList(); threads.ForEach(t => t.Start()); threads.ForEach(t => t.Join());
        Console.WriteLine("\n\nCovers added: {0}   dates and descriptions added: {1}   not found: {2}", pics, notes, missing.Count);
        if (row >= 8) Console.WriteLine("Stopped after several errors in a row. The last one was: {0}\nRun this again to carry on where it stopped.", trouble);
        string list = Path.Combine(covers, "Not found.txt"); if (missing.Count > 0) { File.WriteAllLines(list, missing); Console.WriteLine("The ones not found are listed in Covers\\Not found.txt."); } else if (File.Exists(list)) File.Delete(list);
        return row >= 8 ? 1 : 0;
    }
}
