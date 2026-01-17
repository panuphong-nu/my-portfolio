import { Section } from "./Section";
import { motion } from "framer-motion";
import { Send } from "lucide-react";

// Years for the timeline axis
const YEARS = [2016, 2017, 2018, 2019, 2020, 2021, 2024];

const EDUCATION_ITEMS = [
    {
        title: "Courses and Certifications",
        subtitle: "Different platforms",
        year: 2024,
        color: "bg-white/5",
        align: "right", // Alignment relative to its year line
        row: 1
    },
    {
        title: "System Engineer",
        subtitle: "Universidad Gran Mariscal de Ayacucho",
        year: 2021,
        color: "bg-[#407BFF]/20",
        align: "right",
        row: 2
    },
    {
        title: "Asincronismo con JavaScript",
        subtitle: "Platzi",
        year: 2020,
        color: "bg-white/5",
        align: "center", // Special case for visual placement
        row: 3
    },
    {
        title: "Curso de ReactJS",
        subtitle: "Platzi",
        year: 2019, // Approximate for visual staggering
        color: "bg-white/5",
        align: "right",
        row: 4
    },
    {
        title: "Certified Blockchain Developer",
        subtitle: "Kingsland University",
        year: 2018,
        color: "bg-white/5",
        align: "right",
        row: 5
    }
];

export const Education = () => {
    return (
        <Section id="education" className="bg-[#050511] pt-0">
            <div className="flex items-start justify-between mb-20">
                <div>
                    <h3 className="text-[#407BFF] font-medium mb-1 pl-1">My current</h3>
                    <h2 className="text-4xl md:text-5xl font-bold font-display text-white">Education</h2>
                </div>
                <a
                    href="#contact"
                    className="flex items-center gap-2 px-6 py-2 bg-white/10 hover:bg-white/20 text-white rounded-full transition-all text-sm font-medium backdrop-blur-sm border border-white/5"
                >
                    Let's Talk! <Send size={14} className="text-[#407BFF]" />
                </a>
            </div>

            <div className="relative pt-10 pb-20 overflow-x-auto no-scrollbar">
                <div className="min-w-[800px] px-4">

                    {/* Main Horizontal Line */}
                    <div className="h-0.5 bg-gradient-to-r from-transparent via-[#407BFF] to-transparent opacity-50 mb-12 relative w-full">
                        {/* Year Dots */}
                        <div className="absolute -top-1.5 left-0 w-full flex justify-between px-10">
                            {YEARS.map((year) => (
                                <div key={year} className="flex flex-col items-center gap-4">
                                    <div className="w-3.5 h-3.5 bg-white rounded-full shadow-[0_0_10px_white]"></div>
                                    <span className="text-gray-400 text-xs font-medium">{year}</span>
                                </div>
                            ))}
                        </div>
                    </div>

                    {/* Cards Container */}
                    <div className="relative h-[400px]">
                        {EDUCATION_ITEMS.map((item, index) => {
                            // Calculate position percent roughly based on index/years to match image visual
                            // This is manual tweaking to match the reference image's specific card placement
                            // 2024 is far right, 2016 far left.
                            // Reference image logic:
                            // System Engineer (2021) -> ~70%
                            // Asincronismo (2020) -> ~60%
                            // Curso React (2018/19) -> ~40%
                            // Blockchain (2018) -> ~30%

                            let leftPos = '0%';
                            if (item.year === 2024) leftPos = '85%';
                            if (item.year === 2021) leftPos = '70%';
                            if (item.year === 2020) leftPos = '55%';
                            if (item.year === 2019) leftPos = '40%';
                            if (item.year === 2018) leftPos = '25%';

                            return (
                                <motion.div
                                    key={index}
                                    initial={{ opacity: 0, y: 20 }}
                                    whileInView={{ opacity: 1, y: 0 }}
                                    viewport={{ once: true }}
                                    transition={{ duration: 0.5, delay: index * 0.15 }}
                                    className="absolute flex flex-col items-end"
                                    style={{
                                        left: leftPos,
                                        top: `${(index) * 70}px`,
                                        translateX: '-100%' // Anchor right to the 'year line'
                                    }}
                                >
                                    {/* Vertical connector line */}
                                    <div className="absolute right-0 -top-[100px] bottom-full w-px bg-gradient-to-b from-[#407BFF]/50 to-[#407BFF]/10 h-[calc(100%+20px)]"
                                        style={{ top: `-${(index * 70) + 40}px`, height: `${(index * 70) + 40}px` }}
                                    />

                                    <div className={`
                       relative px-6 py-3 rounded-lg border border-white/5 backdrop-blur-sm
                       ${item.color ? item.color : 'bg-white/5'}
                       min-w-[280px] text-right hover:border-[#407BFF]/30 transition-colors
                    `}>
                                        <h4 className="text-white font-bold text-sm">{item.title}</h4>
                                        <p className="text-gray-400 text-xs mt-1">{item.subtitle}</p>
                                    </div>
                                </motion.div>
                            );
                        })}
                    </div>

                </div>
            </div>
        </Section>
    );
};
