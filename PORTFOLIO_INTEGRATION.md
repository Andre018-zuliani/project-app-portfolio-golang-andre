# Integrasi Modern Portfolio React ke Golang

Dokumentasi integrasi desain React portfolio modern ke dalam aplikasi Golang portfolio yang sudah ada.

## 📁 Struktur Folder Baru

```
project-app-portfolio-golang-andre/
├── templates/
│   ├── base.html              # Layout utama (Tailwind CSS)
│   ├── navbar.html            # Navigation bar
│   ├── hero.html              # Hero section
│   ├── about.html             # About & skills
│   ├── projects.html          # Projects showcase
│   ├── contact-section.html   # Contact form
│   └── footer.html            # Footer
├── internal/
│   ├── data/
│   │   └── portfolio.go       # Data projects & skills (baru)
│   ├── handler/
│   │   └── home_handler.go    # Home page handler (baru)
│   └── ...
├── assets/
│   ├── css/
│   └── js/
└── ...
```

## 🎨 Fitur Desain

### Modern Dark Theme

- Background gradient gelap profesional
- Tailwind CSS untuk styling
- Font Awesome untuk icons
- Responsive design mobile-first

### Komponen Utama

1. **Navigation** - Fixed navbar dengan smooth scroll
2. **Hero Section** - Profile & introduction
3. **About Section** - Biografi & skill bars
4. **Projects Section** - Project cards dengan hover effects
5. **Contact Section** - Form kontak interaktif
6. **Footer** - Social links & copyright

## 🚀 Cara Menggunakan

### 1. Dependencies

Tidak perlu dependencies React tambahan! Sudah menggunakan:

- Go standard library (`html/template`)
- Chi router (sudah ada)
- Tailwind CSS via CDN
- Font Awesome via CDN

### 2. Data Management

Edit `internal/data/portfolio.go` untuk:

- Menambah/edit projects
- Menambah/edit skills
- Mengubah informasi personal

```go
var Projects = []Project{
    {
        ID:          1,
        Title:       "Project Name",
        Description: "Description",
        Technologies: []string{"Tech1", "Tech2"},
        GitHub:      "https://github.com/...",
        Live:        "https://...",
        Image:       "https://...",
    },
}
```

### 3. Render Home Page

Handler otomatis render semua komponen dari `base.html`:

```go
r.Get("/", homeHandler.HomeHandler)
```

Template terpisah di-include dalam `base.html`:

- navbar.html
- hero.html
- about.html
- projects.html
- contact-section.html
- footer.html

## 🎯 Fitur Interaktif

### Smooth Scrolling

```javascript
function scrollTo(sectionId) {
  const element = document.getElementById(sectionId);
  if (element) {
    element.scrollIntoView({ behavior: "smooth" });
  }
}
```

### Contact Form

Form submit ke endpoint REST API:

```javascript
POST / api / contacts;
```

## 📱 Responsive Design

- Mobile: Single column layout
- Tablet: 2 column grid
- Desktop: Full featured layout

Breakpoints: `sm:`, `md:`, `lg:` Tailwind classes

## 🔧 Customization

### Ubah Warna

Edit di `base.html` style section:

```css
:root {
  --primary: #3b82f6; /* Blue */
  --accent: #10b981; /* Green */
}
```

### Ubah Icons

Font Awesome icons siap pakai:

```html
<i class="fab fa-github"></i> <i class="fas fa-envelope"></i>
```

### Ubah Fonts

Sudah menggunakan system fonts via Tailwind. Bisa tambah Google Fonts di `<head>`.

## ✅ Testing

### Run aplikasi

```bash
go run cmd/server/main.go
```

### Akses halaman

```
http://localhost:8080
```

### API endpoints tetap berfungsi

```
GET    /api/projects
POST   /api/projects
GET    /api/experiences
POST   /api/experiences
POST   /api/contacts
```

## 📝 File Templates

| File                 | Fungsi                           |
| -------------------- | -------------------------------- |
| base.html            | Layout utama dengan Tailwind CDN |
| navbar.html          | Navigation bar fixed             |
| hero.html            | Intro & profile picture          |
| about.html           | About section + skill bars       |
| projects.html        | Project cards grid               |
| contact-section.html | Contact form                     |
| footer.html          | Social links footer              |

## 🎨 Color Scheme

- **Primary**: #3b82f6 (Blue)
- **Success**: #10b981 (Green)
- **Warning**: #f59e0b (Amber)
- **Purple**: #a855f7
- **Dark**: #1f2937 (gray-900)

## 🔄 Integrasi dengan Backend

Semua data dari database:

- Projects dari `projects` table
- Experiences dari `experiences` table
- Contact form submit ke `contacts` table via API

## 📦 Production Ready

✅ SEO friendly (semantic HTML)
✅ Accessibility (proper headings, labels)
✅ Performance (CDN assets)
✅ Mobile responsive
✅ Clean code structure
✅ Scalable design

---

**Built with ❤️ - Golang + Tailwind CSS**
