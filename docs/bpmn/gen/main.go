package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// Modelo
// ---------------------------------------------------------------------------

type Point struct {
	X, Y float64
}

func pt(x, y float64) Point { return Point{X: x, Y: y} }

type Node struct {
	ID         string
	Name       string
	Kind       string // start, messageStart, catchMessage, end, sendTask, userTask, serviceTask, task, exclusiveGateway
	Proc       string // "neg" | "ti"
	Lane       string // "negocio" | "producto" | "desarrollo" | "calidad" | "devops"
	X, Y       float64
	W, H       float64
	Lines      []string
	LabelPos   string // "inside" | "below" | "above"
	MessageRef string
	Default    string // flujo por defecto (solo exclusiveGateway)

	In  []string
	Out []string
}

type Flow struct {
	ID         string
	Name       string
	Source     string
	Target     string
	Condition  string
	MessageRef string
	Waypoints  []Point
	Label      *Point // centro del pill en SVG; nil = sin etiqueta dibujada aparte
	Message    bool
}

type LaneDef struct {
	ID, Name   string
	Y, H       float64
	Tint       string
	Header     string
	HeaderText string
	Accent     string
}

const (
	canvasW = 3220.0
	headerH = 80.0
	diH     = 1000.0

	poolX      = 40.0
	poolW      = 3140.0
	poolRight  = poolX + poolW // 3180
	poolLabelW = 38.0
	laneLabelW = 44.0

	pool1Y = 40.0
	pool1H = 120.0
	pool2Y = 180.0
	pool2H = 760.0
	laneH  = 190.0

	taskW  = 150.0
	taskH  = 66.0
	gwSize = 52.0
)

var lanes = []LaneDef{
	{ID: "Lane_Producto", Name: "Producto (PO / Analista)", Y: 180, H: laneH, Tint: "#F4F8FF", Header: "#DBEAFE", HeaderText: "#1E40AF", Accent: "#2563EB"},
	{ID: "Lane_Desarrollo", Name: "Desarrollo", Y: 370, H: laneH, Tint: "#F4FBF7", Header: "#D1FAE5", HeaderText: "#065F46", Accent: "#059669"},
	{ID: "Lane_Calidad", Name: "Calidad (QA)", Y: 560, H: laneH, Tint: "#FFFCF4", Header: "#FEF3C7", HeaderText: "#92400E", Accent: "#D97706"},
	{ID: "Lane_DevOps", Name: "DevOps / SRE", Y: 750, H: laneH, Tint: "#F9F7FF", Header: "#EDE9FE", HeaderText: "#5B21B6", Accent: "#7C3AED"},
}

func palette(lane string) (accent, tint, header, headerText string) {
	if lane == "negocio" {
		return "#0E7490", "#FFFFFF", "#E0F2FE", "#0E7490"
	}
	for _, l := range lanes {
		if l.Name == lane || l.ID == lane {
			return l.Accent, l.Tint, l.Header, l.HeaderText
		}
	}
	// por nombre de lane simplificado
	switch lane {
	case "producto":
		return "#2563EB", "#F4F8FF", "#DBEAFE", "#1E40AF"
	case "desarrollo":
		return "#059669", "#F4FBF7", "#D1FAE5", "#065F46"
	case "calidad":
		return "#D97706", "#FFFCF4", "#FEF3C7", "#92400E"
	case "devops":
		return "#7C3AED", "#F9F7FF", "#EDE9FE", "#5B21B6"
	}
	return "#334155", "#FFFFFF", "#E2E8F0", "#0F172A"
}

func taskNode(id, name, kind, proc, lane string, x, y float64, lines []string, msg string) Node {
	return Node{ID: id, Name: name, Kind: kind, Proc: proc, Lane: lane, X: x, Y: y, W: taskW, H: taskH, Lines: lines, LabelPos: "inside", MessageRef: msg}
}

func startNode(id, name, kind, proc, lane string, x, y float64, lines []string, labelPos, msg string) Node {
	return Node{ID: id, Name: name, Kind: kind, Proc: proc, Lane: lane, X: x, Y: y, W: 36, H: 36, Lines: lines, LabelPos: labelPos, MessageRef: msg}
}

func endNode(id, name, proc, lane string, x, y float64, lines []string, labelPos string) Node {
	return Node{ID: id, Name: name, Kind: "end", Proc: proc, Lane: lane, X: x, Y: y, W: 40, H: 40, Lines: lines, LabelPos: labelPos}
}

func gatewayNode(id, name, proc, lane string, x, y float64, lines []string, labelPos, defaultFlow string) Node {
	return Node{ID: id, Name: name, Kind: "exclusiveGateway", Proc: proc, Lane: lane, X: x, Y: y, W: gwSize, H: gwSize, Lines: lines, LabelPos: labelPos, Default: defaultFlow}
}

func seqFlow(id, name, source, target, cond string, label *Point, wp ...Point) Flow {
	return Flow{ID: id, Name: name, Source: source, Target: target, Condition: cond, Waypoints: wp, Label: label}
}

func msgFlow(id, name, source, target, messageRef string, wp ...Point) Flow {
	return Flow{ID: id, Name: name, Source: source, Target: target, MessageRef: messageRef, Waypoints: wp, Message: true}
}

// ---------------------------------------------------------------------------
// Definición del proceso
// ---------------------------------------------------------------------------

func buildModel() ([]Node, []Flow, []Flow, []Flow) {
	lp := func(x, y float64) *Point { p := pt(x, y); return &p }

	nodes := []Node{
		// ----- Pool 1: Negocio / Cliente (sin carriles) -----
		startNode("NE_Start", "Necesidad de negocio", "start", "neg", "negocio", 160, 100, []string{"Necesidad de negocio"}, "below", ""),
		taskNode("NE_Solicitar", "Solicitar iniciativa", "sendTask", "neg", "negocio", 340, 100, []string{"Solicitar iniciativa"}, "Message_Solicitud"),
		startNode("NE_Recibir", "Recibir entrega", "catchMessage", "neg", "negocio", 2860, 100, []string{"Recibir entrega"}, "above", "Message_Entrega"),
		endNode("NE_End", "Beneficio validado", "neg", "negocio", 3040, 100, []string{"Beneficio validado"}, "below"),

		// ----- Pool 2 · Producto -----
		startNode("P_StartDev", "Solicitud recibida", "messageStart", "ti", "producto", 160, 275, []string{"Solicitud", "recibida"}, "below", "Message_Solicitud"),
		taskNode("P_RefinarHistoria", "Refinar historia y criterios de aceptación", "userTask", "ti", "producto", 340, 275, []string{"Refinar historia", "y criterios de", "aceptación"}, ""),
		gatewayNode("P_GWPriorizada", "¿Priorizada?", "ti", "producto", 520, 275, []string{"¿Priorizada?"}, "above", "F_GWPriorizada_Si"),
		endNode("P_EndAparcada", "Aparcada en backlog", "ti", "producto", 700, 275, []string{"Aparcada en backlog"}, "below"),
		taskNode("P_ValidarResultado", "Validar resultado y comunicar entrega", "sendTask", "ti", "producto", 2860, 275, []string{"Validar resultado", "y comunicar", "entrega"}, "Message_Entrega"),
		endNode("P_EndIniciativa", "Iniciativa cerrada", "ti", "producto", 3040, 275, []string{"Iniciativa cerrada"}, "below"),

		// ----- Pool 2 · Desarrollo -----
		taskNode("P_AnalisisTecnico", "Análisis técnico y estimación", "userTask", "ti", "desarrollo", 700, 465, []string{"Análisis técnico", "y estimación"}, ""),
		gatewayNode("P_GWViable", "¿Viable?", "ti", "desarrollo", 880, 465, []string{"¿Viable?"}, "below", "F_GWViable_Si"),
		taskNode("P_DisenarSolucion", "Diseñar solución", "userTask", "ti", "desarrollo", 1060, 465, []string{"Diseñar solución"}, ""),
		taskNode("P_ImplementarFeature", "Implementar feature", "userTask", "ti", "desarrollo", 1240, 465, []string{"Implementar feature"}, ""),
		taskNode("P_CrearPR", "Crear PR y revisión de código", "userTask", "ti", "desarrollo", 1420, 465, []string{"Crear PR y", "revisión de código"}, ""),
		taskNode("P_PipelineCI", "Pipeline CI (build, tests, SAST)", "serviceTask", "ti", "desarrollo", 1600, 465, []string{"Pipeline CI", "build, tests, SAST"}, ""),
		gatewayNode("P_GWRevisionCI", "¿Revisión y CI OK?", "ti", "desarrollo", 1780, 465, []string{"¿Revisión y CI OK?"}, "below", "F_GWRevisionCI_Si"),

		// ----- Pool 2 · Calidad (QA) -----
		taskNode("P_PruebasQA", "Pruebas funcionales, regresión y UAT en staging", "userTask", "ti", "calidad", 1960, 655, []string{"Pruebas funcionales,", "regresión y UAT", "en staging"}, ""),
		gatewayNode("P_GWAceptado", "¿Aceptado?", "ti", "calidad", 2140, 655, []string{"¿Aceptado?"}, "above", "F_GWAceptado_Si"),
		taskNode("P_RegistrarDefectos", "Registrar defectos (bug report)", "userTask", "ti", "calidad", 2320, 655, []string{"Registrar defectos", "(bug report)"}, ""),

		// ----- Pool 2 · DevOps / SRE -----
		taskNode("P_DesplegarProduccion", "Desplegar a producción (blue/green)", "task", "ti", "devops", 2320, 845, []string{"Desplegar a", "producción", "(blue/green)"}, ""),
		taskNode("P_MonitorearSalud", "Verificar salud y monitorear", "serviceTask", "ti", "devops", 2500, 845, []string{"Verificar salud", "y monitorear"}, ""),
		gatewayNode("P_GWIncidente", "¿Incidente?", "ti", "devops", 2680, 845, []string{"¿Incidente?"}, "below", "F_GWIncidente_No"),
		taskNode("P_RollbackHotfix", "Ejecutar rollback / hotfix", "userTask", "ti", "devops", 2860, 845, []string{"Ejecutar rollback", "/ hotfix"}, ""),
		endNode("P_EndReleaseRevertida", "Release revertida (postmortem)", "ti", "devops", 3040, 845, []string{"Release revertida", "(postmortem)"}, "below"),
	}

	negFlows := []Flow{
		seqFlow("Flow_Neg_1", "", "NE_Start", "NE_Solicitar", "", nil, pt(178, 100), pt(265, 100)),
		seqFlow("Flow_Neg_2", "", "NE_Solicitar", "NE_Recibir", "", nil, pt(415, 100), pt(2842, 100)),
		seqFlow("Flow_Neg_3", "", "NE_Recibir", "NE_End", "", nil, pt(2878, 100), pt(3020, 100)),
	}

	tiFlows := []Flow{
		seqFlow("F_Start_Ref", "", "P_StartDev", "P_RefinarHistoria", "", nil, pt(178, 275), pt(265, 275)),
		seqFlow("F_Ref_GW", "", "P_RefinarHistoria", "P_GWPriorizada", "", nil, pt(415, 275), pt(494, 275)),
		seqFlow("F_GWPriorizada_No", "No", "P_GWPriorizada", "P_EndAparcada", "${priorizada == false}", lp(611, 264), pt(546, 275), pt(680, 275)),
		seqFlow("F_GWPriorizada_Si", "Sí", "P_GWPriorizada", "P_AnalisisTecnico", "", lp(537, 352), pt(520, 301), pt(520, 405), pt(700, 405), pt(700, 432)),
		seqFlow("F_Analisis_GW", "", "P_AnalisisTecnico", "P_GWViable", "", nil, pt(775, 465), pt(854, 465)),
		seqFlow("F_GWViable_No", "No (reformular)", "P_GWViable", "P_RefinarHistoria", "${viable == false}", lp(720, 205), pt(880, 439), pt(880, 205), pt(340, 205), pt(340, 242)),
		seqFlow("F_GWViable_Si", "Sí", "P_GWViable", "P_DisenarSolucion", "", lp(945, 454), pt(906, 465), pt(985, 465)),
		seqFlow("F_Disenar_Impl", "", "P_DisenarSolucion", "P_ImplementarFeature", "", nil, pt(1135, 465), pt(1165, 465)),
		seqFlow("F_Impl_PR", "", "P_ImplementarFeature", "P_CrearPR", "", nil, pt(1315, 465), pt(1345, 465)),
		seqFlow("F_PR_CI", "", "P_CrearPR", "P_PipelineCI", "", nil, pt(1495, 465), pt(1525, 465)),
		seqFlow("F_CI_GW", "", "P_PipelineCI", "P_GWRevisionCI", "", nil, pt(1675, 465), pt(1754, 465)),
		seqFlow("F_GWRevisionCI_No", "No", "P_GWRevisionCI", "P_ImplementarFeature", "${revisionCiOk == false}", lp(1508, 391), pt(1780, 439), pt(1780, 402), pt(1240, 402), pt(1240, 432)),
		seqFlow("F_GWRevisionCI_Si", "Sí", "P_GWRevisionCI", "P_PruebasQA", "", lp(1832, 454), pt(1806, 465), pt(1858, 465), pt(1858, 655), pt(1885, 655)),
		seqFlow("F_Pruebas_GW", "", "P_PruebasQA", "P_GWAceptado", "", nil, pt(2035, 655), pt(2114, 655)),
		seqFlow("F_GWAceptado_No", "No", "P_GWAceptado", "P_RegistrarDefectos", "${aceptado == false}", lp(2205, 644), pt(2166, 655), pt(2245, 655)),
		seqFlow("F_Registrar_Impl", "Correcciones", "P_RegistrarDefectos", "P_ImplementarFeature", "", lp(1780, 581), pt(2320, 622), pt(2320, 592), pt(1240, 592), pt(1240, 498)),
		seqFlow("F_GWAceptado_Si", "Sí", "P_GWAceptado", "P_DesplegarProduccion", "", lp(2158, 702), pt(2140, 681), pt(2140, 845), pt(2245, 845)),
		seqFlow("F_Deploy_Monitor", "", "P_DesplegarProduccion", "P_MonitorearSalud", "", nil, pt(2395, 845), pt(2425, 845)),
		seqFlow("F_Monitor_GW", "", "P_MonitorearSalud", "P_GWIncidente", "", nil, pt(2575, 845), pt(2654, 845)),
		seqFlow("F_GWIncidente_Si", "Sí", "P_GWIncidente", "P_RollbackHotfix", "${incidente == true}", lp(2745, 834), pt(2706, 845), pt(2785, 845)),
		seqFlow("F_Rollback_End", "", "P_RollbackHotfix", "P_EndReleaseRevertida", "", nil, pt(2935, 845), pt(3020, 845)),
		seqFlow("F_GWIncidente_No", "No", "P_GWIncidente", "P_ValidarResultado", "", lp(2720, 264), pt(2680, 819), pt(2680, 275), pt(2785, 275)),
		seqFlow("F_Validar_End", "", "P_ValidarResultado", "P_EndIniciativa", "", nil, pt(2935, 275), pt(3020, 275)),
	}

	msgFlows := []Flow{
		msgFlow("MF_Solicitud", "Solicitud de iniciativa", "NE_Solicitar", "P_StartDev", "Message_Solicitud", pt(340, 133), pt(340, 168), pt(160, 168), pt(160, 257)),
		msgFlow("MF_Entrega", "Notificación de entrega", "P_ValidarResultado", "NE_Recibir", "Message_Entrega", pt(2860, 242), pt(2860, 118)),
	}

	return nodes, negFlows, tiFlows, msgFlows
}

func validate(nodes []Node, negFlows, tiFlows, msgFlows []Flow) error {
	nodeIdx := map[string]int{}
	for i, n := range nodes {
		if _, ok := nodeIdx[n.ID]; ok {
			return fmt.Errorf("id de nodo duplicado: %s", n.ID)
		}
		nodeIdx[n.ID] = i
	}
	seenFlow := map[string]bool{}
	all := append(append(append([]Flow{}, negFlows...), tiFlows...), msgFlows...)
	for _, f := range all {
		if seenFlow[f.ID] {
			return fmt.Errorf("id de flujo duplicado: %s", f.ID)
		}
		seenFlow[f.ID] = true
		src, ok := nodeIdx[f.Source]
		if !ok {
			return fmt.Errorf("flujo %s: source inexistente %s", f.ID, f.Source)
		}
		dst, ok := nodeIdx[f.Target]
		if !ok {
			return fmt.Errorf("flujo %s: target inexistente %s", f.ID, f.Target)
		}
		if !f.Message {
			if nodes[src].Proc != nodes[dst].Proc {
				return fmt.Errorf("flujo %s cruza procesos sin ser mensaje", f.ID)
			}
			nodes[src].Out = append(nodes[src].Out, f.ID)
			nodes[dst].In = append(nodes[dst].In, f.ID)
		}
		if len(f.Waypoints) < 2 {
			return fmt.Errorf("flujo %s: waypoints insuficientes", f.ID)
		}
	}
	for i := range nodes {
		n := &nodes[i]
		if n.Lane == "" {
			return fmt.Errorf("nodo %s sin carril", n.ID)
		}
		if n.Lane != "negocio" && n.Proc == "ti" {
			laneByID := map[string]string{
				"Lane_Producto":   "producto",
				"Lane_Desarrollo": "desarrollo",
				"Lane_Calidad":    "calidad",
				"Lane_DevOps":     "devops",
			}
			found := false
			for _, l := range lanes {
				key := laneByID[l.ID]
				if key == n.Lane {
					if n.Y < l.Y || n.Y >= l.Y+l.H {
						return fmt.Errorf("nodo %s: Y=%.1f fuera del carril %s", n.ID, n.Y, n.Lane)
					}
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("nodo %s: carril desconocido %q", n.ID, n.Lane)
			}
		}
		if n.Kind == "exclusiveGateway" {
			if n.Default != "" && !seenFlow[n.Default] {
				return fmt.Errorf("gateway %s: default inexistente %s", n.ID, n.Default)
			}
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// BPMN 2.0 XML
// ---------------------------------------------------------------------------

func esc(s string) string { return html.EscapeString(s) }

func writeBPMN(path string, nodes []Node, negFlows, tiFlows, msgFlows []Flow) error {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL" xmlns:bpmndi="http://www.omg.org/spec/BPMN/20100524/DI" xmlns:dc="http://www.omg.org/spec/DD/20100524/DC" xmlns:di="http://www.omg.org/spec/DD/20100524/DI" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" id="Definitions_EquipoDesarrolloIT" targetNamespace="urn:equipo-desarrollo-it:bpmn" exporter="OpenCode" exporterVersion="1.0">` + "\n")
	b.WriteString("  <bpmn:message id=\"Message_Solicitud\" name=\"Solicitud de iniciativa\"/>\n")
	b.WriteString("  <bpmn:message id=\"Message_Entrega\" name=\"Notificación de entrega\"/>\n")

	// Collaborations
	b.WriteString("  <bpmn:collaboration id=\"Collaboration_Flujo\">\n")
	b.WriteString("    <bpmn:participant id=\"Participant_Negocio\" name=\"Negocio / Cliente\" processRef=\"Process_Negocio\"/>\n")
	b.WriteString("    <bpmn:participant id=\"Participant_TI\" name=\"Equipo de Desarrollo IT\" processRef=\"Process_TI\"/>\n")
	for _, f := range msgFlows {
		b.WriteString(fmt.Sprintf("    <bpmn:messageFlow id=\"%s\" name=\"%s\" sourceRef=\"%s\" targetRef=\"%s\" messageRef=\"%s\"/>\n",
			esc(f.ID), esc(f.Name), esc(f.Source), esc(f.Target), esc(f.MessageRef)))
	}
	b.WriteString("  </bpmn:collaboration>\n")

	// Process Negocio
	b.WriteString("  <bpmn:process id=\"Process_Negocio\" name=\"Solicitud y validación de entrega (negocio)\" isExecutable=\"false\">\n")
	writeProcessBody(&b, nodes, negFlows, "neg")
	b.WriteString("  </bpmn:process>\n")

	// Process TI
	b.WriteString("  <bpmn:process id=\"Process_TI\" name=\"Desarrollo y entrega de software (equipo IT)\" isExecutable=\"false\">\n")
	b.WriteString("    <bpmn:laneSet id=\"LaneSet_TI\">\n")
	for _, lane := range lanes {
		b.WriteString(fmt.Sprintf("      <bpmn:lane id=\"%s\" name=\"%s\">\n", esc(lane.ID), esc(lane.Name)))
		for _, n := range nodes {
			if n.Proc == "ti" && laneIDForNode(n) == lane.ID {
				b.WriteString("        <bpmn:flowNodeRef>" + esc(n.ID) + "</bpmn:flowNodeRef>\n")
			}
		}
		b.WriteString("      </bpmn:lane>\n")
	}
	b.WriteString("    </bpmn:laneSet>\n")
	writeProcessBody(&b, nodes, tiFlows, "ti")
	b.WriteString("  </bpmn:process>\n")

	// BPMN DI
	b.WriteString("  <bpmndi:BPMNDiagram id=\"BPMNDiagram_Flujo\">\n")
	b.WriteString("    <bpmndi:BPMNPlane id=\"BPMNPlane_Flujo\" bpmnElement=\"Collaboration_Flujo\">\n")
	b.WriteString(fmt.Sprintf("      <bpmndi:BPMNShape id=\"Participant_Negocio_di\" bpmnElement=\"Participant_Negocio\" isHorizontal=\"true\"><dc:Bounds x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\"/></bpmndi:BPMNShape>\n", poolX, pool1Y, poolW, pool1H))
	b.WriteString(fmt.Sprintf("      <bpmndi:BPMNShape id=\"Participant_TI_di\" bpmnElement=\"Participant_TI\" isHorizontal=\"true\"><dc:Bounds x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\"/></bpmndi:BPMNShape>\n", poolX, pool2Y, poolW, pool2H))
	laneX := poolX + poolLabelW
	laneW := poolW - poolLabelW
	for _, lane := range lanes {
		b.WriteString(fmt.Sprintf("      <bpmndi:BPMNShape id=\"%s_di\" bpmnElement=\"%s\" isHorizontal=\"true\"><dc:Bounds x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\"/></bpmndi:BPMNShape>\n", esc(lane.ID), esc(lane.ID), laneX, lane.Y, laneW, lane.H))
	}
	for _, n := range nodes {
		extra := ""
		if n.Kind == "exclusiveGateway" {
			extra = ` isMarkerVisible="true"`
		}
		b.WriteString(fmt.Sprintf("      <bpmndi:BPMNShape id=\"%s_di\" bpmnElement=\"%s\"%s><dc:Bounds x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\"/></bpmndi:BPMNShape>\n",
			esc(n.ID), esc(n.ID), extra, n.X-n.W/2, n.Y-n.H/2, n.W, n.H))
	}
	allFlows := append(append(append([]Flow{}, negFlows...), tiFlows...), msgFlows...)
	for _, f := range allFlows {
		b.WriteString(fmt.Sprintf("      <bpmndi:BPMNEdge id=\"%s_di\" bpmnElement=\"%s\">\n", esc(f.ID), esc(f.ID)))
		for _, p := range f.Waypoints {
			b.WriteString(fmt.Sprintf("        <di:waypoint x=\"%.0f\" y=\"%.0f\"/>\n", p.X, p.Y))
		}
		b.WriteString("      </bpmndi:BPMNEdge>\n")
	}
	b.WriteString("    </bpmndi:BPMNPlane>\n")
	b.WriteString("  </bpmndi:BPMNDiagram>\n")
	b.WriteString("</bpmn:definitions>\n")

	data := []byte(b.String())
	if err := checkXML(data); err != nil {
		return fmt.Errorf("XML mal formado: %w", err)
	}
	return os.WriteFile(path, data, 0o644)
}

func checkXML(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func laneIDForNode(n Node) string {
	switch n.Lane {
	case "producto":
		return "Lane_Producto"
	case "desarrollo":
		return "Lane_Desarrollo"
	case "calidad":
		return "Lane_Calidad"
	case "devops":
		return "Lane_DevOps"
	}
	return ""
}

func writeProcessBody(b *strings.Builder, nodes []Node, flows []Flow, proc string) {
	for _, n := range nodes {
		if n.Proc != proc {
			continue
		}
		writeFlowNode(b, n, "    ")
	}
	for _, f := range flows {
		if f.Condition != "" {
			b.WriteString(fmt.Sprintf("    <bpmn:sequenceFlow id=\"%s\" name=\"%s\" sourceRef=\"%s\" targetRef=\"%s\">\n", esc(f.ID), esc(f.Name), esc(f.Source), esc(f.Target)))
			b.WriteString(fmt.Sprintf("      <bpmn:conditionExpression xsi:type=\"bpmn:tFormalExpression\">%s</bpmn:conditionExpression>\n", esc(f.Condition)))
			b.WriteString("    </bpmn:sequenceFlow>\n")
		} else {
			nameAttr := ""
			if f.Name != "" {
				nameAttr = fmt.Sprintf(" name=\"%s\"", esc(f.Name))
			}
			b.WriteString(fmt.Sprintf("    <bpmn:sequenceFlow id=\"%s\"%s sourceRef=\"%s\" targetRef=\"%s\"/>\n", esc(f.ID), nameAttr, esc(f.Source), esc(f.Target)))
		}
	}
}

func writeFlowNode(b *strings.Builder, n Node, ind string) {
	attrs := fmt.Sprintf("id=\"%s\" name=\"%s\"", esc(n.ID), esc(n.Name))
	switch n.Kind {
	case "start":
		if len(n.Out) == 0 {
			b.WriteString(fmt.Sprintf("%s<bpmn:startEvent %s/>\n", ind, attrs))
		} else {
			b.WriteString(fmt.Sprintf("%s<bpmn:startEvent %s>\n", ind, attrs))
			for _, f := range n.Out {
				b.WriteString(ind + "  <bpmn:outgoing>" + esc(f) + "</bpmn:outgoing>\n")
			}
			b.WriteString(ind + "</bpmn:startEvent>\n")
		}
	case "messageStart":
		b.WriteString(fmt.Sprintf("%s<bpmn:startEvent %s>\n", ind, attrs))
		for _, f := range n.Out {
			b.WriteString(ind + "  <bpmn:outgoing>" + esc(f) + "</bpmn:outgoing>\n")
		}
		b.WriteString(fmt.Sprintf("%s  <bpmn:messageEventDefinition id=\"MessageEventDefinition_%s\" messageRef=\"%s\"/>\n", ind, esc(n.ID), esc(n.MessageRef)))
		b.WriteString(ind + "</bpmn:startEvent>\n")
	case "catchMessage":
		b.WriteString(fmt.Sprintf("%s<bpmn:intermediateCatchEvent %s>\n", ind, attrs))
		for _, f := range n.In {
			b.WriteString(ind + "  <bpmn:incoming>" + esc(f) + "</bpmn:incoming>\n")
		}
		for _, f := range n.Out {
			b.WriteString(ind + "  <bpmn:outgoing>" + esc(f) + "</bpmn:outgoing>\n")
		}
		b.WriteString(fmt.Sprintf("%s  <bpmn:messageEventDefinition id=\"MessageEventDefinition_%s\" messageRef=\"%s\"/>\n", ind, esc(n.ID), esc(n.MessageRef)))
		b.WriteString(ind + "</bpmn:intermediateCatchEvent>\n")
	case "end":
		b.WriteString(fmt.Sprintf("%s<bpmn:endEvent %s>\n", ind, attrs))
		for _, f := range n.In {
			b.WriteString(ind + "  <bpmn:incoming>" + esc(f) + "</bpmn:incoming>\n")
		}
		b.WriteString(ind + "</bpmn:endEvent>\n")
	case "sendTask", "userTask", "serviceTask", "task":
		tag := "bpmn:" + n.Kind
		extra := ""
		if n.Kind == "sendTask" && n.MessageRef != "" {
			extra = fmt.Sprintf(" messageRef=\"%s\"", esc(n.MessageRef))
		}
		if len(n.In)+len(n.Out) == 0 {
			b.WriteString(fmt.Sprintf("%s<%s %s%s/>\n", ind, tag, attrs, extra))
		} else {
			b.WriteString(fmt.Sprintf("%s<%s %s%s>\n", ind, tag, attrs, extra))
			for _, f := range n.In {
				b.WriteString(ind + "  <bpmn:incoming>" + esc(f) + "</bpmn:incoming>\n")
			}
			for _, f := range n.Out {
				b.WriteString(ind + "  <bpmn:outgoing>" + esc(f) + "</bpmn:outgoing>\n")
			}
			b.WriteString(fmt.Sprintf("%s</%s>\n", ind, tag))
		}
	case "exclusiveGateway":
		extra := " gatewayDirection=\"Diverging\""
		if n.Default != "" {
			extra += fmt.Sprintf(" default=\"%s\"", esc(n.Default))
		}
		b.WriteString(fmt.Sprintf("%s<bpmn:exclusiveGateway %s%s>\n", ind, attrs, extra))
		for _, f := range n.In {
			b.WriteString(ind + "  <bpmn:incoming>" + esc(f) + "</bpmn:incoming>\n")
		}
		for _, f := range n.Out {
			b.WriteString(ind + "  <bpmn:outgoing>" + esc(f) + "</bpmn:outgoing>\n")
		}
		b.WriteString(ind + "</bpmn:exclusiveGateway>\n")
	default:
		panic("tipo de nodo desconocido: " + n.Kind)
	}
}

// ---------------------------------------------------------------------------
// SVG
// ---------------------------------------------------------------------------

func nf(v float64) string {
	if math.Abs(v-math.Round(v)) < 1e-6 {
		return strconv.FormatFloat(math.Round(v), 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

func svgText(x, y float64, text, attrs string) string {
	return fmt.Sprintf("<text x=\"%s\" y=\"%s\" %s>%s</text>", nf(x), nf(y), attrs, esc(text))
}

func roundedPath(points []Point, radius float64) string {
	if len(points) == 0 {
		return ""
	}
	if len(points) == 1 {
		return fmt.Sprintf("M %s %s", nf(points[0].X), nf(points[0].Y))
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "M %s %s", nf(points[0].X), nf(points[0].Y))
	if len(points) == 2 {
		fmt.Fprintf(&sb, " L %s %s", nf(points[1].X), nf(points[1].Y))
		return sb.String()
	}
	for i := 1; i < len(points)-1; i++ {
		a, b, c := points[i-1], points[i], points[i+1]
		inLen := math.Hypot(b.X-a.X, b.Y-a.Y)
		outLen := math.Hypot(c.X-b.X, c.Y-b.Y)
		if inLen < 1e-6 || outLen < 1e-6 {
			continue
		}
		rr := math.Min(radius, math.Min(inLen/2, outLen/2))
		pre := Point{X: b.X - (b.X-a.X)/inLen*rr, Y: b.Y - (b.Y-a.Y)/inLen*rr}
		post := Point{X: b.X + (c.X-b.X)/outLen*rr, Y: b.Y + (c.Y-b.Y)/outLen*rr}
		fmt.Fprintf(&sb, " L %s %s Q %s %s %s %s", nf(pre.X), nf(pre.Y), nf(b.X), nf(b.Y), nf(post.X), nf(post.Y))
	}
	last := points[len(points)-1]
	fmt.Fprintf(&sb, " L %s %s", nf(last.X), nf(last.Y))
	return sb.String()
}

func estTextWidth(s string, fontSize float64, bold bool) float64 {
	factor := 0.55
	if bold {
		factor = 0.59
	}
	// Ajuste por caracteres anchos / estrechos.
	var units float64
	for _, r := range s {
		switch r {
		case 'i', 'l', 'I', 'j', 't', 'f', 'r', '1', '.', ',', ' ', ':', ';', '(', ')':
			units += 0.58
		case 'm', 'M', 'w', 'W', '@', '%':
			units += 1.45
		case '¿', '?', '—':
			units += 1.15
		default:
			units += 1.0
		}
	}
	return units * fontSize * factor * 0.82
}

func drawFlowLabel(f Flow) string {
	if f.Label == nil {
		return ""
	}
	fs := 10.4
	txt := f.Name
	w := estTextWidth(txt, fs, true) + 14
	h := 18.0
	rect := fmt.Sprintf("<rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\" rx=\"9\" fill=\"#FFFFFF\" stroke=\"#E2E8F0\" stroke-width=\"0.9\"/>",
		nf(f.Label.X-w/2), nf(f.Label.Y-h/2), nf(w), nf(h))
	text := svgText(f.Label.X, f.Label.Y+3.6, txt, fmt.Sprintf(`text-anchor="middle" font-size="%s" font-weight="600" fill="#334155"`, nf(fs)))
	return rect + text
}

func iconUser(x, y float64, color string) string {
	return fmt.Sprintf(`<g fill="none" stroke="%s" stroke-width="1.15" stroke-linecap="round" stroke-linejoin="round">`+
		`<circle cx="%s" cy="%s" r="2.25"/>`+
		`<path d="M %s %s C %s %s, %s %s, %s %s C %s %s, %s %s, %s %s"/>`+
		`</g>`,
		color,
		nf(x+5.5), nf(y+3.0),
		nf(x+0.8), nf(y+10.6), nf(x+0.8), nf(y+7.2), nf(x+2.6), nf(y+6.0), nf(x+5.5), nf(y+6.0),
		nf(x+8.4), nf(y+6.0), nf(x+10.2), nf(y+7.2), nf(x+10.2), nf(y+10.6))
}

func iconGear(x, y float64, color string) string {
	cx, cy := x+5.5, y+5.5
	var sb strings.Builder
	fmt.Fprintf(&sb, `<g fill="none" stroke="%s" stroke-width="1.1" stroke-linecap="round">`, color)
	fmt.Fprintf(&sb, `<circle cx="%s" cy="%s" r="3.2"/>`, nf(cx), nf(cy))
	fmt.Fprintf(&sb, `<circle cx="%s" cy="%s" r="1.0" fill="%s" stroke="none"/>`, nf(cx), nf(cy), color)
	for i := 0; i < 8; i++ {
		ang := float64(i) * math.Pi / 4
		x1, y1 := cx+3.6*math.Cos(ang), cy+3.6*math.Sin(ang)
		x2, y2 := cx+4.8*math.Cos(ang), cy+4.8*math.Sin(ang)
		fmt.Fprintf(&sb, `<line x1="%s" y1="%s" x2="%s" y2="%s"/>`, nf(x1), nf(y1), nf(x2), nf(y2))
	}
	sb.WriteString("</g>")
	return sb.String()
}

func iconEnvelope(x, y, w, h float64, color string) string {
	return fmt.Sprintf(`<g fill="#FFFFFF" stroke="%s" stroke-width="1.15" stroke-linejoin="round">`+
		`<rect x="%s" y="%s" width="%s" height="%s" rx="1.2"/>`+
		`<path d="M %s %s L %s %s L %s %s" fill="none"/>`+
		`</g>`,
		color,
		nf(x), nf(y), nf(w), nf(h),
		nf(x+0.7), nf(y+0.9), nf(x+w/2), nf(y+h/2+0.9), nf(x+w-0.7), nf(y+0.9))
}

func drawNode(n Node) string {
	accent, _, _, _ := palette(n.Lane)
	var sb strings.Builder

	switch n.Kind {
	case "sendTask", "userTask", "serviceTask", "task":
		rx := 11.0
		fmt.Fprintf(&sb, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="#FFFFFF" stroke="%s" stroke-width="1.6" filter="url(#shadow)"/>`,
			nf(n.X-n.W/2), nf(n.Y-n.H/2), nf(n.W), nf(n.H), nf(rx), accent)
		ix, iy := n.X-n.W/2+8.5, n.Y-n.H/2+8.0
		hasIcon := false
		switch n.Kind {
		case "userTask":
			sb.WriteString(iconUser(ix, iy, accent))
			hasIcon = true
		case "serviceTask":
			sb.WriteString(iconGear(ix, iy, accent))
			hasIcon = true
		case "sendTask":
			sb.WriteString(iconEnvelope(ix+0.1, iy+1.6, 10.2, 7.6, accent))
			hasIcon = true
		}
		tx := n.X
		if hasIcon {
			tx = n.X + 3.5
		}
		lines := n.Lines
		if len(lines) == 0 {
			lines = []string{n.Name}
		}
		baselines := lineBaselines(n.Y, len(lines), 11.2)
		for i, line := range lines {
			sb.WriteString(svgText(tx, baselines[i], line, fmt.Sprintf(`text-anchor="middle" font-size="11.2" font-weight="600" fill="#1E293B"`)))
		}

	case "exclusiveGateway":
		pts := fmt.Sprintf("%s,%s %s,%s %s,%s %s,%s",
			nf(n.X), nf(n.Y-26),
			nf(n.X+26), nf(n.Y),
			nf(n.X), nf(n.Y+26),
			nf(n.X-26), nf(n.Y))
		fmt.Fprintf(&sb, `<polygon points="%s" fill="#FFFBEB" stroke="#D97706" stroke-width="1.6" stroke-linejoin="round" filter="url(#shadow)"/>`, pts)
		fmt.Fprintf(&sb, `<g stroke="#B45309" stroke-width="1.9" stroke-linecap="round"><line x1="%s" y1="%s" x2="%s" y2="%s"/><line x1="%s" y1="%s" x2="%s" y2="%s"/></g>`,
			nf(n.X-8), nf(n.Y-8), nf(n.X+8), nf(n.Y+8),
			nf(n.X-8), nf(n.Y+8), nf(n.X+8), nf(n.Y-8))
		lines := n.Lines
		if len(lines) == 0 {
			lines = []string{n.Name}
		}
		var base float64
		if n.LabelPos == "above" {
			base = n.Y - 26 - 10
			// si hay varias líneas, apilar hacia arriba
			for i := range lines {
				sb.WriteString(svgText(n.X, base-float64(len(lines)-1-i)*13.5, lines[i], `text-anchor="middle" font-size="11.2" font-weight="700" fill="#0F172A"`))
			}
		} else {
			base = n.Y + 26 + 16
			for i, line := range lines {
				sb.WriteString(svgText(n.X, base+float64(i)*13.5, line, `text-anchor="middle" font-size="11.2" font-weight="700" fill="#0F172A"`))
			}
		}

	case "start", "messageStart", "catchMessage":
		r := n.W / 2
		switch n.Kind {
		case "start", "messageStart":
			fmt.Fprintf(&sb, `<circle cx="%s" cy="%s" r="%s" fill="#DCFCE7" stroke="#15803D" stroke-width="1.7" filter="url(#shadow)"/>`, nf(n.X), nf(n.Y), nf(r))
			if n.Kind == "messageStart" {
				sb.WriteString(iconEnvelope(n.X-8, n.Y-5.4, 16, 10.8, "#166534"))
			}
		case "catchMessage":
			fmt.Fprintf(&sb, `<circle cx="%s" cy="%s" r="%s" fill="#CCFBF1" stroke="#0F766E" stroke-width="1.7" filter="url(#shadow)"/>`, nf(n.X), nf(n.Y), nf(r))
			fmt.Fprintf(&sb, `<circle cx="%s" cy="%s" r="%s" fill="none" stroke="#0F766E" stroke-width="1.1"/>`, nf(n.X), nf(n.Y), nf(r-4))
			sb.WriteString(iconEnvelope(n.X-7.2, n.Y-4.9, 14.4, 9.8, "#0F766E"))
		}
		lines := n.Lines
		if len(lines) == 0 {
			lines = []string{n.Name}
		}
		if n.LabelPos == "above" {
			lastBase := n.Y - r - 8
			for i, line := range lines {
				y := lastBase - float64(len(lines)-1-i)*13.5
				sb.WriteString(svgText(n.X, y, line, `text-anchor="middle" font-size="11.2" font-weight="600" fill="#0F172A"`))
			}
		} else {
			firstBase := n.Y + r + 15
			for i, line := range lines {
				sb.WriteString(svgText(n.X, firstBase+float64(i)*13.5, line, `text-anchor="middle" font-size="11.2" font-weight="600" fill="#0F172A"`))
			}
		}

	case "end":
		r := n.W / 2
		fmt.Fprintf(&sb, `<circle cx="%s" cy="%s" r="%s" fill="#FEE2E2" stroke="#DC2626" stroke-width="3.2" filter="url(#shadow)"/>`, nf(n.X), nf(n.Y), nf(r))
		lines := n.Lines
		if len(lines) == 0 {
			lines = []string{n.Name}
		}
		if n.LabelPos == "above" {
			lastBase := n.Y - r - 8
			for i, line := range lines {
				sb.WriteString(svgText(n.X, lastBase-float64(len(lines)-1-i)*13.5, line, `text-anchor="middle" font-size="11.2" font-weight="600" fill="#0F172A"`))
			}
		} else {
			firstBase := n.Y + r + 15
			for i, line := range lines {
				sb.WriteString(svgText(n.X, firstBase+float64(i)*13.5, line, `text-anchor="middle" font-size="11.2" font-weight="600" fill="#0F172A"`))
			}
		}
	}
	return sb.String()
}

func lineBaselines(cy float64, count int, fs float64) []float64 {
	switch count {
	case 1:
		return []float64{cy + 4}
	case 2:
		return []float64{cy - 3, cy + 11}
	default:
		res := make([]float64, count)
		start := cy - 12
		for i := range res {
			res[i] = start + float64(i)*14
		}
		return res
	}
}

func writeSVG(path string, nodes []Node, negFlows, tiFlows, msgFlows []Flow) error {
	var sb strings.Builder
	totalH := headerH + diH
	sb.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" font-family="'Liberation Sans', 'DejaVu Sans', Arial, sans-serif">`, nf(canvasW), nf(totalH), nf(canvasW), nf(totalH)))
	sb.WriteString("\n")

	// defs
	sb.WriteString(`<defs>
  <filter id="shadow" x="-15%" y="-20%" width="130%" height="150%">
    <feDropShadow dx="0" dy="1.4" stdDeviation="1.8" flood-color="#0F172A" flood-opacity="0.10"/>
  </filter>
  <marker id="arrowSeq" viewBox="0 0 10 10" refX="9.2" refY="5" markerWidth="9" markerHeight="9" markerUnits="userSpaceOnUse" orient="auto">
    <path d="M 0 0 L 10 5 L 0 10 Z" fill="#334155"/>
  </marker>
  <marker id="arrowMsg" viewBox="0 0 10 10" refX="9.4" refY="5" markerWidth="10" markerHeight="10" markerUnits="userSpaceOnUse" orient="auto">
    <path d="M 0 0.6 L 9.4 5 L 0 9.4" fill="none" stroke="#64748B" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>
  </marker>
</defs>
`)
	// fondo
	sb.WriteString(fmt.Sprintf(`<rect x="0" y="0" width="%s" height="%s" fill="#FFFFFF"/>`+"\n", nf(canvasW), nf(totalH)))

	// ------------------------- Cabecera -------------------------
	sb.WriteString(svgText(40, 40, "Desarrollo y entrega de software — flujo BPMN del equipo IT", `font-size="25" font-weight="700" fill="#0F172A"`))
	sb.WriteString("\n")
	sb.WriteString(svgText(40, 64, "Del refinamiento de la historia al despliegue en producción · carriles por rol, decisiones XOR, retrabajo y gestión de incidentes", `font-size="12.8" fill="#475569"`))
	sb.WriteString("\n")

	// Leyenda
	sb.WriteString(`<rect x="2370" y="12" width="810" height="56" rx="12" fill="#F8FAFC" stroke="#E2E8F0" stroke-width="1"/>` + "\n")
	sb.WriteString(`<circle cx="2400" cy="40" r="8" fill="#DCFCE7" stroke="#15803D" stroke-width="1.7"/>` + "\n")
	sb.WriteString(svgText(2414, 44, "Inicio / fin", `font-size="11.2" font-weight="600" fill="#334155"`))
	sb.WriteString(`<rect x="2498" y="32" width="24" height="16" rx="4" fill="#FFFFFF" stroke="#059669" stroke-width="1.5"/>` + "\n")
	sb.WriteString(svgText(2530, 44, "Tarea", `font-size="11.2" font-weight="600" fill="#334155"`))
	sb.WriteString(iconGear(2593, 34, "#059669"))
	sb.WriteString(svgText(2613, 44, "Tarea automática", `font-size="11.2" font-weight="600" fill="#334155"`))
	sb.WriteString(`<polygon points="2748,29 2759,40 2748,51 2737,40" fill="#FEF3C7" stroke="#D97706" stroke-width="1.5"/><g stroke="#B45309" stroke-width="1.5" stroke-linecap="round"><line x1="2744" y1="36" x2="2752" y2="44"/><line x1="2744" y1="44" x2="2752" y2="36"/></g>` + "\n")
	sb.WriteString(svgText(2765, 44, "Decisión XOR", `font-size="11.2" font-weight="600" fill="#334155"`))
	sb.WriteString(`<line x1="2890" y1="40" x2="2918" y2="40" stroke="#64748B" stroke-width="1.6" stroke-dasharray="4 3" marker-end="url(#arrowMsg)"/><circle cx="2889" cy="40" r="2.8" fill="#FFFFFF" stroke="#64748B" stroke-width="1.4"/>` + "\n")
	sb.WriteString(svgText(2927, 44, "Mensaje", `font-size="11.2" font-weight="600" fill="#334155"`))
	sb.WriteString(`<line x1="40" y1="82" x2="3180" y2="82" stroke="#E2E8F0" stroke-width="1"/>` + "\n")

	// ------------------------- Diagrama -------------------------
	sb.WriteString(fmt.Sprintf(`<g transform="translate(0 %s)">`+"\n", nf(headerH)))

	// Pool 1 (Negocio)
	sb.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="#FFFFFF" stroke="#64748B" stroke-width="1.5"/>`+"\n", poolX, pool1Y, poolW, pool1H))
	sb.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="#334155" stroke="#64748B" stroke-width="1.5"/>`+"\n", poolX, pool1Y, poolLabelW, pool1H))
	fmt.Fprintf(&sb, `<text x="59" y="100" transform="rotate(-90 59 100)" text-anchor="middle" font-size="12" font-weight="700" fill="#F8FAFC">Negocio / Cliente</text>`+"\n")

	// Pool 2 (Equipo IT) y carriles
	// fondo blanco del pool
	sb.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="#FFFFFF"/>`+"\n", poolX, pool2Y, poolW, pool2H))
	laneX := poolX + poolLabelW
	laneW := poolW - poolLabelW
	for _, l := range lanes {
		sb.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="%s"/>`+"\n", laneX, l.Y, laneW, l.H, l.Tint))
		sb.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="%s"/>`+"\n", laneX, l.Y, laneLabelW, l.H, l.Header))
		lcx := laneX + laneLabelW/2
		lcy := l.Y + l.H/2
		fmt.Fprintf(&sb, `<text x="%s" y="%s" transform="rotate(-90 %s %s)" text-anchor="middle" font-size="11.2" font-weight="700" fill="%s">%s</text>`+"\n", nf(lcx), nf(lcy), nf(lcx), nf(lcy), l.HeaderText, esc(l.Name))
	}
	// separadores de carriles
	for i := 1; i < len(lanes); i++ {
		y := lanes[i].Y
		sb.WriteString(fmt.Sprintf(`<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#94A3B8" stroke-width="1"/>`+"\n", laneX, y, poolRight, y))
	}
	// línea vertical tras cabecera de carril
	sb.WriteString(fmt.Sprintf(`<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#94A3B8" stroke-width="1" opacity="0.55"/>`+"\n", laneX+laneLabelW, pool2Y, laneX+laneLabelW, pool2Y+pool2H))
	// banda del pool 2
	sb.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="#1E293B" stroke="#475569" stroke-width="1.5"/>`+"\n", poolX, pool2Y, poolLabelW, pool2H))
	fmt.Fprintf(&sb, `<text x="59" y="560" transform="rotate(-90 59 560)" text-anchor="middle" font-size="14" font-weight="700" fill="#F8FAFC">Equipo de Desarrollo IT</text>`+"\n")
	// borde exterior pool 2
	sb.WriteString(fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="none" stroke="#475569" stroke-width="1.8"/>`+"\n", poolX, pool2Y, poolW, pool2H))

	// Flujos de mensaje (debajo de los nodos)
	for _, f := range msgFlows {
		d := roundedPath(f.Waypoints, 10)
		fmt.Fprintf(&sb, `<path d="%s" fill="none" stroke="#64748B" stroke-width="1.6" stroke-dasharray="6 5" stroke-linejoin="round" marker-end="url(#arrowMsg)"/>`+"\n", d)
		start := f.Waypoints[0]
		sb.WriteString(fmt.Sprintf(`<circle cx="%s" cy="%s" r="3.2" fill="#FFFFFF" stroke="#64748B" stroke-width="1.5"/>`+"\n", nf(start.X), nf(start.Y)))
	}

	// Flujos de secuencia
	seqFlows := append(append([]Flow{}, negFlows...), tiFlows...)
	for _, f := range seqFlows {
		d := roundedPath(f.Waypoints, 9)
		fmt.Fprintf(&sb, `<path d="%s" fill="none" stroke="#334155" stroke-width="1.7" stroke-linejoin="round" marker-end="url(#arrowSeq)"/>`+"\n", d)
	}

	// Nodos
	for _, n := range nodes {
		sb.WriteString(drawNode(n))
		sb.WriteString("\n")
	}

	// Etiquetas de flujos (encima de líneas y nodos)
	for _, f := range append(seqFlows, msgFlows...) {
		if f.Label == nil {
			continue
		}
		sb.WriteString(drawFlowLabel(f))
		sb.WriteString("\n")
	}

	sb.WriteString("</g>\n")

	// Footer
	sb.WriteString(svgText(40, 1062, "Nota: las rutas «No» representan retrabajo, reformulación o excepciones; los mensajes (línea discontinua) conectan al equipo IT con el negocio.", `font-size="10.8" fill="#64748B"`))
	sb.WriteString("\n")
	sb.WriteString(svgText(3180, 1062, "BPMN 2.0 · equipo-desarrollo-it.bpmn / .svg / .png", `text-anchor="end" font-size="10.8" fill="#64748B"`))
	sb.WriteString("\n")
	sb.WriteString("</svg>\n")

	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

func main() {
	outDir := "."
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	nodes, negFlows, tiFlows, msgFlows := buildModel()
	if err := validate(nodes, negFlows, tiFlows, msgFlows); err != nil {
		fmt.Fprintln(os.Stderr, "error de modelo:", err)
		os.Exit(1)
	}
	// Recalcular In/Out tras validar (validate los añadió)
	bpmnPath := filepath.Join(outDir, "equipo-desarrollo-it.bpmn")
	svgPath := filepath.Join(outDir, "equipo-desarrollo-it.svg")
	if err := writeBPMN(bpmnPath, nodes, negFlows, tiFlows, msgFlows); err != nil {
		fmt.Fprintln(os.Stderr, "error escribiendo BPMN:", err)
		os.Exit(1)
	}
	if err := writeSVG(svgPath, nodes, negFlows, tiFlows, msgFlows); err != nil {
		fmt.Fprintln(os.Stderr, "error escribiendo SVG:", err)
		os.Exit(1)
	}
	fmt.Printf("OK: %d nodos, %d flujos de proceso, %d flujos de mensaje\n", len(nodes), len(negFlows)+len(tiFlows), len(msgFlows))
	fmt.Println("BPMN:", bpmnPath)
	fmt.Println("SVG :", svgPath)
}
