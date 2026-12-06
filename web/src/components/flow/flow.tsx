import "./flow.css";

import {
  type Edge,
  type EdgeTypes,
  type Node,
  type NodeTypes,
  ReactFlow,
  ReactFlowProvider,
  useReactFlow,
} from "@xyflow/react";
import { type RefObject, useEffect, useRef } from "react";

import { cn } from "@/lib/utils";

/** Every graph on the site (frontend.md): a React Flow diagram to read, not to edit. Nothing moves, pans, zooms or
 * takes focus; the view fits the graph. Its colours are the tokens' (flow.css), so it follows the theme. `label`
 * names the figure; put a text equivalent of the graph inside `children` (a list for screen readers, a legend). */
const fit = { padding: "8%" } as const;

/** Fits the graph again whenever its box changes size (a panel dragged, a phone turned, a tab shown): React Flow's
 * own fitView runs once, often before the box has its final size. */
function Refit({ box }: { box: RefObject<HTMLDivElement | null> }) {
  const { fitView } = useReactFlow();
  useEffect(() => {
    const el = box.current;
    if (!el) return;
    const observer = new ResizeObserver(() => {
      void fitView(fit);
    });
    observer.observe(el);
    return () => {
      observer.disconnect();
    };
  }, [box, fitView]);
  return null;
}

export function Flow({
  nodes,
  edges,
  nodeTypes,
  edgeTypes,
  label,
  className,
  children,
}: {
  nodes: Node[];
  edges: Edge[];
  nodeTypes: NodeTypes;
  edgeTypes: EdgeTypes;
  label: string;
  className?: string | undefined;
  children?: React.ReactNode;
}) {
  const box = useRef<HTMLDivElement>(null);
  return (
    <figure role="group" aria-label={label} className={cn("flex flex-col", className)}>
      <div
        ref={box}
        aria-hidden="true"
        className="of-flow aspect-[600/340] w-full overflow-hidden rounded-md border border-rule bg-enamel"
      >
        <ReactFlowProvider>
          <ReactFlow
            nodes={nodes}
            edges={edges}
            nodeTypes={nodeTypes}
            edgeTypes={edgeTypes}
            fitView
            fitViewOptions={fit}
            minZoom={0.2}
            nodesDraggable={false}
            nodesConnectable={false}
            nodesFocusable={false}
            edgesFocusable={false}
            elementsSelectable={false}
            panOnDrag={false}
            panOnScroll={false}
            zoomOnScroll={false}
            zoomOnPinch={false}
            zoomOnDoubleClick={false}
            preventScrolling={false}
            disableKeyboardA11y
            proOptions={{ hideAttribution: true }}
          >
            <Refit box={box} />
          </ReactFlow>
        </ReactFlowProvider>
      </div>
      {children}
    </figure>
  );
}
