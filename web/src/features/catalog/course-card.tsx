import { Link } from "@tanstack/react-router";

import type { CourseSummary } from "@/api/client";
import { count, duration, levelName } from "@/lib/format";

import { CourseCover } from "./course-cover";

/** A course in the catalogue: its cover, title, subtitle, what is in it and how long, its level. */
export function CourseCard({ course }: { course: CourseSummary }) {
  const c = course.item_counts;
  const parts = [
    count(course.section_count, "section"),
    c.lecture ? count(c.lecture, "lecture") : "",
    c.quiz ? count(c.quiz, "quiz", "quizzes") : "",
    c.lab ? count(c.lab, "lab") : "",
    c.challenge ? count(c.challenge, "challenge") : "",
  ].filter(Boolean);
  return (
    <li className="group relative flex flex-col">
      <CourseCover
        id={course.id}
        className="rounded-md border border-rule transition-colors group-hover:border-spark group-has-[a:focus-visible]:outline-2 group-has-[a:focus-visible]:outline-offset-2 group-has-[a:focus-visible]:outline-(--focus)"
      />
      <div className="flex flex-1 flex-col gap-1 pt-3">
        <h3 className="leading-snug font-semibold">
          {/* The whole card is the link's target (::after), the title its accessible name */}
          <Link
            to="/courses/$course"
            params={{ course: course.id }}
            className="after:absolute after:inset-0 group-hover:underline focus-visible:outline-none"
          >
            {course.title}
          </Link>
        </h3>
        <p className="line-clamp-2 text-sm text-ink-soft">{course.subtitle}</p>
        <p className="mt-1 text-xs text-ink-soft">
          {parts.join(", ")} · {duration(course.minutes)}
        </p>
        <span className="text-xs font-medium text-ink-soft">{levelName[course.level]}</span>
      </div>
    </li>
  );
}
