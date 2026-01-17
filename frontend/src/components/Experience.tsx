import { Section } from "./Section";
import { motion } from "framer-motion";
import { Send } from "lucide-react";

const EXPERIENCE = [
    {
        role: "Software Developer",
        company: "Oxoft",
        period: "Aug 2018 - Sep 2020",
        description: "Fullstack developer working on SPA development in web environment with ReactJS, Redux, HTML5, and CSS3, consuming API Restful developed with Laravel, and small API Restful with Golang using Echo and Gorm. Using PostgreSQL as database manager."
    },
    {
        role: "Frontend Developer",
        company: "_Coderio",
        period: "Mar 2021 - Jul 2021",
        description: "Remote Frontend Developer, using Typescript, Jest, ReactJS with hooks and Redux, implementing MaterialUI library to build up interfaces. Leading the frontend team on the projects I have been working on. Always working under SCRUM methodology."
    },
    {
        role: "System Engineer",
        company: "Lean Tech",
        period: "Sep 2021 - Present",
        description: "Developing user interfaces using ReactJS with hooks, implementing React Query as state manager. Also, performing code reviews to improve code quality and designing architecture for frontend apps to deliver reliable and stable features."
    }
];

export const Experience = () => {
    return (
        <Section id="experience" className="bg-[#050511] pt-0">
            <div className="flex items-start justify-between mb-16">
                <div>
                    <h3 className="text-[#407BFF] font-medium mb-1 pl-1">My Job</h3>
                    <h2 className="text-4xl md:text-5xl font-bold font-display text-white">Experience</h2>
                </div>
                <a
                    href="#contact"
                    className="flex items-center gap-2 px-6 py-2 bg-white/10 hover:bg-white/20 text-white rounded-full transition-all text-sm font-medium backdrop-blur-sm border border-white/5"
                >
                    Let's Talk! <Send size={14} className="text-[#407BFF]" />
                </a>
            </div>

            <div className="relative ml-0 md:ml-10 space-y-12">
                {/* Continuous Line */}
                <div className="absolute left-[7px] md:left-[180px] top-2 bottom-0 w-0.5 bg-gradient-to-b from-[#407BFF] via-[#407BFF]/50 to-transparent opacity-30"></div>

                {EXPERIENCE.map((exp, index) => (
                    <motion.div
                        key={index}
                        initial={{ opacity: 0, y: 20 }}
                        whileInView={{ opacity: 1, y: 0 }}
                        viewport={{ once: true }}
                        transition={{ duration: 0.5, delay: index * 0.1 }}
                        className="relative grid md:grid-cols-[180px_auto] gap-8 md:gap-16 group"
                    >
                        {/* Left Side: Date & Company */}
                        <div className="pl-6 md:pl-0 md:text-right md:pr-8">
                            <h4 className="text-white font-bold text-lg mb-1">{exp.period}</h4>
                            <p className="text-gray-400 text-sm">{exp.company}</p>
                        </div>

                        {/* Center Dot */}
                        <div className="absolute left-0 md:left-[180px] top-1.5 md:top-2 -translate-x-[5px] md:-translate-x-1/2 z-10">
                            <div className="w-4 h-4 bg-[#050511] rounded-full border-[3px] border-white group-hover:border-[#407BFF] transition-colors shadow-[0_0_10px_rgba(255,255,255,0.2)] group-hover:shadow-[0_0_15px_rgba(64,123,255,0.5)]"></div>
                        </div>

                        {/* Right Side: Role & Desc */}
                        <div className="pl-6 md:pl-0 pb-4">
                            <h3 className="text-xl font-bold text-white mb-3 group-hover:text-[#407BFF] transition-colors">{exp.role}</h3>
                            <p className="text-gray-400 leading-relaxed text-sm max-w-3xl">
                                {exp.description}
                            </p>
                        </div>
                    </motion.div>
                ))}
            </div>
        </Section>
    );
};
