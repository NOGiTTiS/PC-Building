import { ThemeToggle } from '@/components/ThemeToggle'

export default function Home() {
  return (
    <div className="min-h-screen flex flex-col bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100 transition-colors duration-300 font-sans">
      <header className="sticky top-0 z-50 bg-white/80 dark:bg-slate-900/80 backdrop-blur-md border-b border-slate-200 dark:border-slate-800 transition-colors">
        <div className="max-w-6xl mx-auto px-6 h-16 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="w-9 h-9 bg-brand-500 rounded-xl flex items-center justify-center text-white font-bold text-lg shadow-md shadow-brand-500/30">
              TU
            </div>
            <div>
              <h1 className="font-bold text-slate-900 dark:text-white text-base leading-tight">
                TUNorth-PC Building Simulator
              </h1>
              <p className="text-[11px] text-slate-500 dark:text-slate-400 font-sans">
                Web-based Interactive 3D Simulation
              </p>
            </div>
          </div>
          <ThemeToggle />
        </div>
      </header>

      <main className="flex-1 max-w-6xl w-full mx-auto px-6 py-12 space-y-8">
        <div className="bg-gradient-to-br from-[#5f06c4] via-[#430293] to-[#2f0463] text-white p-8 md:p-12 rounded-3xl shadow-xl">
          <span className="inline-block bg-white/10 backdrop-blur-md border border-white/20 text-brand-200 text-xs font-semibold tracking-wider uppercase px-3 py-1 rounded-full mb-3">
            Phase 1 Environment Ready
          </span>
          <h2 className="text-3xl md:text-4xl font-bold tracking-tight">
            TUNorth-PC Building Simulator
          </h2>
          <p className="text-brand-100 text-sm mt-3 max-w-2xl">
            ระบบจำลองการประกอบเครื่องคอมพิวเตอร์แบบตอบโต้บนเว็บ ผสมผสาน Cisco IT Essentials Virtual Desktop และ PC Building Simulator
          </p>
          <div className="mt-6 flex flex-wrap gap-4">
            <button className="bg-brand-500 hover:bg-brand-600 active:scale-95 text-white px-5 py-2.5 rounded-xl text-xs font-semibold shadow-md shadow-brand-900/20 transition-all cursor-pointer">
              Primary Action
            </button>
            <button className="border-2 border-white/30 text-white hover:bg-white/10 active:scale-95 px-5 py-2.5 rounded-xl text-xs font-semibold transition-all cursor-pointer">
              Explore Catalog
            </button>
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="bg-white dark:bg-slate-900 p-6 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-xs">
            <h3 className="font-bold text-slate-900 dark:text-white text-base mb-2">
              Free Build Mode
            </h3>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              ประกอบคอมพิวเตอร์ได้อย่างอิสระ เลือกชิ้นส่วน ปรับแต่ง และคำนวณกำลังไฟ Real-time
            </p>
          </div>
          <div className="bg-white dark:bg-slate-900 p-6 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-xs">
            <h3 className="font-bold text-slate-900 dark:text-white text-base mb-2">
              Learn Mode
            </h3>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              เรียนรู้ขั้นตอนการประกอบ 6 Layer ตามหลักวิชาการ Cisco IT Essentials
            </p>
          </div>
          <div className="bg-white dark:bg-slate-900 p-6 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-xs">
            <h3 className="font-bold text-slate-900 dark:text-white text-base mb-2">
              Virtual Boot & Benchmark
            </h3>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              จำลองการเปิดเครื่อง Virtual BIOS และประมวลผลคะแนน TUNorth-Bench
            </p>
          </div>
        </div>
      </main>
    </div>
  )
}
