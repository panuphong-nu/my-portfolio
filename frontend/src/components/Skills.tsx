import { Section } from "./Section";
import { motion } from "framer-motion";
import { Canvas } from "@react-three/fiber";
import { Stars, Float, PerspectiveCamera } from "@react-three/drei";
import { FaReact, FaNodeJs, FaPython, FaDocker, FaAws, FaGitAlt } from "react-icons/fa";
import { SiTypescript, SiTailwindcss, SiNextdotjs, SiMongodb, SiPostgresql, SiLinux } from "react-icons/si";

const skills = [
    { name: "React", icon: FaReact, color: "#61DAFB", level: "Advanced" },
    { name: "TypeScript", icon: SiTypescript, color: "#3178C6", level: "Advanced" },
    { name: "Next.js", icon: SiNextdotjs, color: "#000000", level: "Advanced" },
    { name: "Tailwind CSS", icon: SiTailwindcss, color: "#38B2AC", level: "Advanced" },
    { name: "Node.js", icon: FaNodeJs, color: "#339933", level: "Intermediate" },
    { name: "Python", icon: FaPython, color: "#3776AB", level: "Intermediate" },
    { name: "PostgreSQL", icon: SiPostgresql, color: "#336791", level: "Intermediate" },
    { name: "MongoDB", icon: SiMongodb, color: "#47A248", level: "Intermediate" },
    { name: "Docker", icon: FaDocker, color: "#2496ED", level: "Intermediate" },
    { name: "AWS", icon: FaAws, color: "#FF9900", level: "Beginner" },
    { name: "Git", icon: FaGitAlt, color: "#F05032", level: "Advanced" },
    { name: "Linux", icon: SiLinux, color: "#FCC624", level: "Intermediate" },
];

const SkillCard = ({ skill, index }: { skill: typeof skills[0], index: number }) => {
    return (
        <motion.div
            initial={{ opacity: 0, y: 20 }}
            whileInView={{ opacity: 1, y: 0 }}
            viewport={{ once: true }}
            transition={{ duration: 0.5, delay: index * 0.1 }}
        >
            <div className="group relative bg-white/5 backdrop-blur-lg border border-white/10 p-6 rounded-2xl hover:border-primary-500/50 transition-colors duration-300">
                <div className="absolute inset-0 bg-linear-to-br from-primary-500/5 to-purple-500/5 rounded-2xl opacity-0 group-hover:opacity-100 transition-opacity duration-300" />

                <div className="relative flex flex-col items-center gap-4">
                    <div
                        className="p-4 rounded-xl bg-white/5 group-hover:bg-white/10 transition-colors duration-300"
                        style={{ color: skill.color }}
                    >
                        <skill.icon className="text-4xl" />
                    </div>

                    <h3 className="text-lg font-bold text-gray-200">{skill.name}</h3>

                    <div className="w-full bg-gray-700 h-1.5 rounded-full overflow-hidden">
                        <motion.div
                            className="h-full rounded-full"
                            style={{ backgroundColor: skill.color }}
                            initial={{ width: 0 }}
                            whileInView={{ width: skill.level === 'Advanced' ? '90%' : skill.level === 'Intermediate' ? '70%' : '40%' }}
                            transition={{ duration: 1, delay: 0.5 + index * 0.1 }}
                        />
                    </div>
                    <span className="text-xs text-gray-400">{skill.level}</span>
                </div>
            </div>
        </motion.div>
    );
};

const Background = () => {
    return (
        <div className="absolute inset-0 z-0 pointer-events-none opacity-40">
            <Canvas>
                <PerspectiveCamera makeDefault position={[0, 0, 10]} />
                <Stars radius={100} depth={50} count={5000} factor={4} saturation={0} fade speed={1} />
                <Float speed={2} rotationIntensity={1} floatIntensity={1}>
                    <mesh position={[5, 5, -10]} rotation={[0, 0.5, 0]}>
                        <torusGeometry args={[3, 0.2, 16, 100]} />
                        <meshStandardMaterial color="#6366f1" wireframe transparent opacity={0.3} />
                    </mesh>
                    <mesh position={[-5, -5, -10]} rotation={[0.5, 0, 0]}>
                        <dodecahedronGeometry args={[4, 0]} />
                        <meshStandardMaterial color="#a855f7" wireframe transparent opacity={0.3} />
                    </mesh>
                </Float>
                <ambientLight intensity={0.5} />
            </Canvas>
        </div>
    );
};

export const Skills = () => {
    return (
        <Section id="skills" className="relative">
            <Background />

            <div className="relative z-10">
                <motion.div
                    initial={{ opacity: 0, y: 20 }}
                    whileInView={{ opacity: 1, y: 0 }}
                    viewport={{ once: true }}
                    transition={{ duration: 0.6 }}
                    className="text-center mb-16"
                >
                    <h2 className="text-3xl md:text-4xl font-bold mb-6 font-display">
                        Technical <span className="text-primary-500">Skills</span>
                    </h2>
                    <p className="text-gray-600 dark:text-gray-300 max-w-2xl mx-auto">
                        A showcase of the technologies and tools I work with to bring ideas to life.
                    </p>
                </motion.div>

                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
                    {skills.map((skill, index) => (
                        <SkillCard key={skill.name} skill={skill} index={index} />
                    ))}
                </div>
            </div>
        </Section>
    );
};
