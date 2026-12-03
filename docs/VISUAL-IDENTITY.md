# **Txlog: Visual Identity & UI Style Guide**

## **1. Brand Overview**

The **Txlog** brand is about organization, transaction history and infrastructure management. The UI uses the Kumo UI
design system. Its style is neutral, corporate and structured, like a modern dashboard.

- **Brand Personality:** Professional, Reliable, Organized, Neutral, Accessible.
- **Design Style:** Clean layout, semantic tokens, thin borders, much data that is easy to read.

## **2. Color Palette (Kumo UI Tokens)**

The color palette uses only **Kumo UI semantic tokens** (for example, `text-kumo-default` and `bg-kumo-canvas`). These
tokens use the `--kumo-*` variables. Do not write hex values, and do not use the color classes of Tailwind.

### **Surfaces & Backgrounds**

- **Canvas (`bg-kumo-canvas`):** The base background of the application. Light and neutral.
- **Control (`bg-kumo-control`):** Background for interactive elements, cards, and primary containers on top of canvas.
- **Tint (`bg-kumo-tint`):** Subtle background for hovers, selected states, or secondary container highlights.

### **Text Colors**

- **Default (`text-kumo-default`):** Primary text color. Used for headings, body text, and critical information.
- **Subtle (`text-kumo-subtle`):** Secondary text color. Used for descriptions, table headers, and less emphasized data.
- **Muted (`text-kumo-muted`):** Tertiary text color. Used for placeholders, disabled states, and very minor metadata.

### **Borders**

- **Line (`border-kumo-line`):** Standard borders for cards, inputs, and structural separation.
- **Hairline (`border-kumo-hairline`):** Very subtle dividers (like table rows or navbar bottom border).

### **Semantic & Accent Colors**

Used for actions, status indicators, and alerts.

- **Brand (`kumo-brand`):** Primary actions, text links, active tabs, and main CTAs.
- **Danger (`kumo-danger`):** Errors, destructive actions (Delete), and critical vulnerabilities.
- **Warning (`kumo-warning`):** Warnings, pending states, and medium/high severity indicators.
- **Success (`kumo-success`):** Success messages, positive trends, and "Fixed" statuses.

## **3. Typography**

The typography is easy to read and is the same on all pages.

- **Primary & Secondary Font:** _Inter_
- **Weights:**
  - Regular (400) for body and secondary text (`font-normal`).
  - Medium (500) for most UI controls, buttons, and subtle emphasis (`font-medium`).
  - Semi-Bold (600) and Bold (700) for headings and important numeric data (`font-semibold`, `font-bold`).
- **Note:** Do not use the old `Poppins` font.

## **4. Iconography**

- **Icon Library:** [Phosphor Icons](https://phosphoricons.com/)
- **Style:** Outlined/Vazado (`weight="regular"`).
- **Implementation:** Inline SVG. Do not use CDNs or JS libraries to render icons.
- **Stroke Width:** `stroke-width="16"` on a `viewBox="0 0 256 256"`.
- **Note:** Do not use the old `Lucide` icon library.

## **5. UI Elements**

### **Buttons**

All buttons use the `data-kumo-component="Button"` style.

- **Primary Button:** `bg-kumo-brand` text `white`, rounded-lg.
- **Ghost/Secondary Button:** Transparent background, `text-kumo-brand` or `text-kumo-danger`, `hover:bg-kumo-tint`.
- **Focus:** Must have `focus-visible:ring-2 focus-visible:ring-kumo-brand`.

### **Inputs & Selects**

All form elements use `data-kumo-component="Input"` or `data-kumo-component="Select"`.

- **Background:** `bg-kumo-canvas` or `bg-kumo-control`.
- **Border:** `border-kumo-line` with `rounded-lg`.
- **Text:** `text-kumo-default` (sm or base size).
- **Focus:** `focus:border-kumo-brand focus:ring-2 focus:ring-kumo-brand/20`.

### **Cards & Containers**

- **Background:** `bg-kumo-control`
- **Border:** `border-kumo-line`
- **Border Radius:** `rounded-xl` or `rounded-lg`.
- **Shadow:** `shadow-sm` (minimal depth).

### **Tables**

- Use `<table class="kumo-table">` for all tables.
- There are no borders between columns, only thin horizontal lines.
- Header text is usually `text-kumo-subtle` and in capital letters.
- When the pointer is on a row, its background is `bg-kumo-tint`.

### **Empty States**

- Use only text, or text with one graphic.
- Do not use decorative icons. Write a short and clear `text-kumo-default` message in a container with padding.

### **Modals & Dialogs**

- **Border Radius:** `rounded-xl`.
- **Backdrop:** Blurred or dark semi-transparent overlay.
- Modal headers have a thin bottom border (`border-kumo-line`) and an `X` icon that closes the modal.
