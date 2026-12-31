/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        // Neutral dark palette — app ini dipakai lama, jangan bikin mata lelah
        ink: {
          950: '#0a0a0b',
          900: '#121214',
          850: '#17171a',
          800: '#1c1c20',
          700: '#26262b',
          600: '#33333a',
          500: '#4a4a54',
          400: '#6b6b78',
          300: '#9494a1',
          200: '#c2c2cc',
          100: '#e6e6ec',
        },
        accent: {
          DEFAULT: '#7c5cff',
          hover: '#6b4ae8',
          muted: '#7c5cff26',
        },
        ok: '#3ecf8e',
        warn: '#f5a623',
        bad: '#f0564a',
      },
      fontFamily: {
        mono: ['ui-monospace', 'SFMono-Regular', 'Menlo', 'monospace'],
      },
    },
  },
  plugins: [],
}
