# 🛡️ Cloud Posture Dashboard

[![Backend: Go](https://img.shields.io/badge/Backend-Go-00ADD8?logo=go&logoColor=white)](#)
[![Frontend: HTML/Vanilla JS](https://img.shields.io/badge/Frontend-HTML%2FVanilla%20JS-E34F26?logo=html5&logoColor=white)](#)
[![Concept: Cloud Security](https://img.shields.io/badge/Concept-Cloud%20Security-blue)](#)

> A centralized observability dashboard that empowers Cloud and DevOps engineers to track, prioritize, and remediate cloud environment misconfigurations effectively.

## 📖 Executive Summary

Modern cloud environments are highly complex and prone to critical misconfigurations, such as public storage buckets, unauthenticated access ports, or excessive IAM permissions. These vulnerabilities are historically difficult to track across distributed services. Without clear prioritization, resolution times are dragged down, exposing the organization to greater risk.

**Cloud Posture Dashboard** solves this by providing a unified, single-pane-of-glass view of security findings across various cloud providers. It introduces a dynamic **Risk Scoring System** that goes beyond generic severity labels, allowing technical teams and management to immediately identify and act upon the most critical vulnerabilities first.

---

## 🚀 Impact & Business Value

- **Reduced Mean Time to Resolve (MTTR):** Centralizing issues eliminates context-switching, significantly decreasing the time it takes engineers to analyze and fix misconfigurations.
- **Data-Driven Prioritization:** Moves beyond static "High/Medium/Low" labels by computing an actionable risk score based on real exposure, privilege level, and resource sensitivity.
- **Enhanced Visibility:** Provides a cohesive view over disjointed cloud environments (e.g., AWS, Azure) to measure overall security posture at a glance.

---

## ✨ Key Features

1. **Integrated Misconfiguration Dashboard**: A clean, tabulated operational view displaying severity, cloud provider, and a bespoke risk score.
2. **Dynamic Risk Scoring**: An automated metric calculated from contextual risk factors (Severity, Exposure Level, Privileges, Sensitivity) rather than subjective assignment.
3. **Smart Filtering & Sorting**: Powerful controls to filter by specific cloud architectures and automatically present the highest-risk vulnerabilities at the top of the queue.
4. **Rapid Investigation**: Detailed views allow engineers to uncover root causes and quickly pivot to remediation.

---

## 🛠️ Technology Stack

- **Backend:** Golang (Go) – Delivers a high-performance, lightweight RESTful API capable of rapidly serving and calculating misconfiguration data dynamically.
- **Frontend:** HTML5, CSS3, & Vanilla JavaScript – A lightweight, responsive dashboard that operates without heavy frameworks, emphasizing low latency and core web principles.

---

## 📸 Application Previews

### Main Dashboard Interface
![Cloud Posture Dashboard View](design/screenshots/Dashboard.png)

### Issue Detail & Investigation View
![Issue Detail Interface](design/screenshots/detail.png)

---

## ⚙️ Testing Steps (Local Setup)

### Prerequisites
- [Go (Golang)](https://go.dev/doc/install) installed on your machine.

### 1. Initialize and Run the Backend API
Navigate to the `backend` folder and execute the Go application:
```bash
cd backend
go run main.go
```
*The API will begin serving on `http://localhost:8080/issues`*

### 2. Launch the Frontend Dashboard
Since the frontend is built entirely using lightweight HTML & Vanilla JS, no build steps or local servers are required.

Simply locate the `index.html` file inside the `frontend` directory and **open it directly in your web browser** by double-clicking it.

---

### 👤 Target Audience / Persona
Crafted specifically for **Cloud Engineers, DevOps Engineers, and Security Analysts** managing complex cloud deployments who require actionable clarity into systemic risks.