# Engineering Writeup: Cloud Posture Dashboard

## 🏗️ Solution Architecture Overview
The Cloud Posture Dashboard acts as a high-performance, centralized observability plane for remediating cloud misconfigurations. The architecture specifically decouples the data aggregation tier from the presentation tier to ensure low latency and maintainability.

- **Backend API (Golang):** Chosen for its rapid execution capabilities, type safety, and efficient concurrency. The REST API manages the ingestion of vulnerability data, executes the complex business logic for dynamic risk scoring, and handles parameter-based filtering (e.g., `/issues?severity=high`).
- **Frontend UI (HTML5, Vanilla JS):** A lightweight, zero-dependency client interface. This architectural choice explicitly avoids framework bloat while delivering swift client-side DOM updates, rendering dynamic tables, and ensuring cross-browser compatibility.

## 🔑 Key Engineering Capabilities

### 1. Unified Dashboard Visibility
Aggregates dispersed findings from multiple cloud providers into a single, comprehensive, and highly readable data grid.

### 2. Contextual Risk Scoring Engine
To solve the issue of alert fatigue, we transitioned from static severity labels to a computed **Risk Score Algorithm**. The system mathematically weights multiple dimensions to identify true vulnerability:
- **Base Severity:** The intrinsic CVSS or static weight of the underlying misconfiguration.
- **Exposure Level:** Is the impacted resource isolated inside a Virtual Private Cloud (VPC), or exposed to the public internet?
- **Privilege/Identity Impact:** Does this misconfiguration allow for lateral movement or administrative privilege escalation?
- **Resource Sensitivity:** Is this asset processing PII, PHI, or production-critical financial data?

### 3. Dynamic Filtering & Intelligent Sorting
The interface empowers operators to slice massive datasets by environment and provider in real-time. Automated descending sorts guarantee that the most volatile, highest-risk edge cases are immediately forced to the top of the engineer's queue.

## ⚖️ Strategic Trade-offs & Prioritization
During the development lifecycle, engineering effort was heavily prioritized toward the **Risk Scoring Engine** rather than complex UI animations. By optimizing the algorithmic presentation of *what to fix first*, the tool directly enhances technical decision-making speed—providing far more business value than aesthetic overhead.

## 📈 Core Success Metrics (KPIs)
To measure the long-term effectiveness of the deployment, the team targets:
- **📉 MTTR Reduction:** Significant decrease in Mean Time to Resolve for critical vulnerabilities.
- **🎯 Remediation Focus:** A higher percentage of genuine high-risk items remediated compared to cosmetic low-risk items.
- **⏱️ Triage Efficiency:** A massive reduction in the manual hours analysts spend correlating alerts across disparate dashboards.
