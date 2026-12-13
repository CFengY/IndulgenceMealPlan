/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        gray: {
          50: '#f7f8f3', 100: '#eef3eb', 200: '#e1e8df', 300: '#d7dfd9',
          400: '#93a59a', 500: '#64756b', 600: '#52645b', 700: '#30483c',
          800: '#192b24', 900: '#10201b',
        },
        brand: {
          50: '#edf8ef', 100: '#d7efe0', 200: '#acdcbf', 300: '#89d2a1',
          400: '#50b484', 500: '#258359', 600: '#14684a', 700: '#10513c',
          800: '#103e30', 900: '#0f3228', 950: '#0c271f',
        },
      },
    },
  },
  plugins: [],
}
