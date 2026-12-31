export namespace main {
	
	export class ActionableJobView {
	    action: string;
	    pipelineId: number;
	    runId: number;
	    jobId: number;
	    jobName: string;
	    stageName: string;
	    status: string;
	    waitMs: number;
	    params: number[];
	    pipelineName: string;
	
	    static createFrom(source: any = {}) {
	        return new ActionableJobView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action = source["action"];
	        this.pipelineId = source["pipelineId"];
	        this.runId = source["runId"];
	        this.jobId = source["jobId"];
	        this.jobName = source["jobName"];
	        this.stageName = source["stageName"];
	        this.status = source["status"];
	        this.waitMs = source["waitMs"];
	        this.params = source["params"];
	        this.pipelineName = source["pipelineName"];
	    }
	}
	export class AppState {
	    loggedIn: boolean;
	    orgId: string;
	    orgName: string;
	    site: string;
	    baseUrl: string;
	    redirectUri: string;
	
	    static createFrom(source: any = {}) {
	        return new AppState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.loggedIn = source["loggedIn"];
	        this.orgId = source["orgId"];
	        this.orgName = source["orgName"];
	        this.site = source["site"];
	        this.baseUrl = source["baseUrl"];
	        this.redirectUri = source["redirectUri"];
	    }
	}
	export class BatchResult {
	    batchId: string;
	    items: store.BatchItem[];
	
	    static createFrom(source: any = {}) {
	        return new BatchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batchId = source["batchId"];
	        this.items = this.convertValues(source["items"], store.BatchItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BatchRunItem {
	    label: string;
	    inv: runconfig.RunInvocation;
	
	    static createFrom(source: any = {}) {
	        return new BatchRunItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.inv = this.convertValues(source["inv"], runconfig.RunInvocation);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BatchRunRequest {
	    pipelineId: number;
	    items: BatchRunItem[];
	    delayMs: number;
	    stopOnError: boolean;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new BatchRunRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.items = this.convertValues(source["items"], BatchRunItem);
	        this.delayMs = source["delayMs"];
	        this.stopOnError = source["stopOnError"];
	        this.title = source["title"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CheckConfigView {
	    config: projectcheck.Config;
	    hasKey: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CheckConfigView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config = this.convertValues(source["config"], projectcheck.Config);
	        this.hasKey = source["hasKey"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CheckReportRequest {
	    projectName: string;
	    repoPath: string;
	    since: string;
	    until: string;
	    branches: string;
	    excludeMerges: boolean;
	    outputDir: string;
	
	    static createFrom(source: any = {}) {
	        return new CheckReportRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectName = source["projectName"];
	        this.repoPath = source["repoPath"];
	        this.since = source["since"];
	        this.until = source["until"];
	        this.branches = source["branches"];
	        this.excludeMerges = source["excludeMerges"];
	        this.outputDir = source["outputDir"];
	    }
	}
	export class CheckReportView {
	    markdown: string;
	    path: string;
	    since: string;
	    until: string;
	    commitCount: number;
	    fallback: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new CheckReportView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.markdown = source["markdown"];
	        this.path = source["path"];
	        this.since = source["since"];
	        this.until = source["until"];
	        this.commitCount = source["commitCount"];
	        this.fallback = source["fallback"];
	        this.message = source["message"];
	    }
	}
	export class CommandHistory {
	    id: number;
	    time: number;
	    source: string;
	    command: string;
	    cwd: string;
	    exitCode: number;
	    durationMs: number;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CommandHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = source["time"];
	        this.source = source["source"];
	        this.command = source["command"];
	        this.cwd = source["cwd"];
	        this.exitCode = source["exitCode"];
	        this.durationMs = source["durationMs"];
	        this.truncated = source["truncated"];
	    }
	}
	export class ExportReportRequest {
	    type: string;
	    format: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportReportRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.format = source["format"];
	        this.path = source["path"];
	    }
	}
	export class ExportResult {
	    path: string;
	    rows: number;
	
	    static createFrom(source: any = {}) {
	        return new ExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.rows = source["rows"];
	    }
	}
	export class JobActionItem {
	    pipelineId: number;
	    runId: number;
	    jobId: number;
	    pipelineName: string;
	    stageName: string;
	    jobName: string;
	    status: string;
	    action: string;
	    params: number[];
	
	    static createFrom(source: any = {}) {
	        return new JobActionItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.runId = source["runId"];
	        this.jobId = source["jobId"];
	        this.pipelineName = source["pipelineName"];
	        this.stageName = source["stageName"];
	        this.jobName = source["jobName"];
	        this.status = source["status"];
	        this.action = source["action"];
	        this.params = source["params"];
	    }
	}
	export class JobActionRequest {
	    action: string;
	    items: JobActionItem[];
	    comment: string;
	
	    static createFrom(source: any = {}) {
	        return new JobActionRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action = source["action"];
	        this.items = this.convertValues(source["items"], JobActionItem);
	        this.comment = source["comment"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LocalCommand {
	    id: string;
	    name: string;
	    command: string;
	    cwd: string;
	    envJson: string;
	    shortcut: string;
	    confirm: boolean;
	    showInRun: boolean;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new LocalCommand(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.command = source["command"];
	        this.cwd = source["cwd"];
	        this.envJson = source["envJson"];
	        this.shortcut = source["shortcut"];
	        this.confirm = source["confirm"];
	        this.showInRun = source["showInRun"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class NamespaceNode {
	    groupId: number;
	    parentId: number;
	    name: string;
	    path: string;
	    fullPath: string;
	    visibility: string;
	    count: number;
	    children?: NamespaceNode[];
	
	    static createFrom(source: any = {}) {
	        return new NamespaceNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groupId = source["groupId"];
	        this.parentId = source["parentId"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.fullPath = source["fullPath"];
	        this.visibility = source["visibility"];
	        this.count = source["count"];
	        this.children = this.convertValues(source["children"], NamespaceNode);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SourceView {
	    sign: string;
	    type: string;
	    label: string;
	    repo: string;
	    branch: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sign = source["sign"];
	        this.type = source["type"];
	        this.label = source["label"];
	        this.repo = source["repo"];
	        this.branch = source["branch"];
	    }
	}
	export class PipelineDetailView {
	    pipelineId: number;
	    name: string;
	    groupId: number;
	    envName: string;
	    type: string;
	    tags: string[];
	    params: runconfig.ParamDef[];
	    sources: SourceView[];
	    denied: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PipelineDetailView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.name = source["name"];
	        this.groupId = source["groupId"];
	        this.envName = source["envName"];
	        this.type = source["type"];
	        this.tags = source["tags"];
	        this.params = this.convertValues(source["params"], runconfig.ParamDef);
	        this.sources = this.convertValues(source["sources"], SourceView);
	        this.denied = source["denied"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PipelineFilter {
	    keyword: string;
	    group: string;
	    mode: string;
	    fullText: boolean;
	    caseSensitive: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PipelineFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keyword = source["keyword"];
	        this.group = source["group"];
	        this.mode = source["mode"];
	        this.fullText = source["fullText"];
	        this.caseSensitive = source["caseSensitive"];
	    }
	}
	export class PipelineGroupView {
	    id: number;
	    name: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new PipelineGroupView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.count = source["count"];
	    }
	}
	export class PipelineSearchResult {
	    items: store.PipelineRecord[];
	    ranges: Record<number, Array<search.Range>>;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new PipelineSearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], store.PipelineRecord);
	        this.ranges = this.convertValues(source["ranges"], Array<search.Range>, true);
	        this.count = source["count"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RelationEdge {
	    from: number;
	    to: number;
	    type: string;
	    confidence: string;
	    evidence: string;
	
	    static createFrom(source: any = {}) {
	        return new RelationEdge(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.type = source["type"];
	        this.confidence = source["confidence"];
	        this.evidence = source["evidence"];
	    }
	}
	export class RelationDetailView {
	    pipelineId: number;
	    upstream: RelationEdge[];
	    downstream: RelationEdge[];
	    cycle: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RelationDetailView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.upstream = this.convertValues(source["upstream"], RelationEdge);
	        this.downstream = this.convertValues(source["downstream"], RelationEdge);
	        this.cycle = source["cycle"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class RelationFilter {
	    pipelineId: number;
	    relationType: string;
	
	    static createFrom(source: any = {}) {
	        return new RelationFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.relationType = source["relationType"];
	    }
	}
	export class RelationNode {
	    pipelineId: number;
	    name: string;
	    upstream: number;
	    downstream: number;
	    cycle: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RelationNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.name = source["name"];
	        this.upstream = source["upstream"];
	        this.downstream = source["downstream"];
	        this.cycle = source["cycle"];
	    }
	}
	export class RelationGraph {
	    nodes: RelationNode[];
	    edges: RelationEdge[];
	    cycles: number[][];
	
	    static createFrom(source: any = {}) {
	        return new RelationGraph(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodes = this.convertValues(source["nodes"], RelationNode);
	        this.edges = this.convertValues(source["edges"], RelationEdge);
	        this.cycles = source["cycles"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class RelationSyncResult {
	    pipelines: number;
	    relations: number;
	    links: number;
	    errors: number;
	
	    static createFrom(source: any = {}) {
	        return new RelationSyncResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelines = source["pipelines"];
	        this.relations = source["relations"];
	        this.links = source["links"];
	        this.errors = source["errors"];
	    }
	}
	export class ReleasePage {
	    items: store.ReleaseRecord[];
	    page: number;
	    hasMore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ReleasePage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], store.ReleaseRecord);
	        this.page = source["page"];
	        this.hasMore = source["hasMore"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RepoPipelineLink {
	    pipelineId: number;
	    name: string;
	    relationType: string;
	    sign: string;
	    branch: string;
	
	    static createFrom(source: any = {}) {
	        return new RepoPipelineLink(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.name = source["name"];
	        this.relationType = source["relationType"];
	        this.sign = source["sign"];
	        this.branch = source["branch"];
	    }
	}
	export class RepoDetailView {
	    repo: store.RepositoryRecord;
	    pipelines: RepoPipelineLink[];
	
	    static createFrom(source: any = {}) {
	        return new RepoDetailView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repo = this.convertValues(source["repo"], store.RepositoryRecord);
	        this.pipelines = this.convertValues(source["pipelines"], RepoPipelineLink);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RepoFilter {
	    keyword: string;
	    nav: string;
	    groupId: number;
	    sort: string;
	
	    static createFrom(source: any = {}) {
	        return new RepoFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keyword = source["keyword"];
	        this.nav = source["nav"];
	        this.groupId = source["groupId"];
	        this.sort = source["sort"];
	    }
	}
	export class RepoListResult {
	    items: store.RepositoryRecord[];
	    counts: Record<string, number>;
	    relCounts: Record<number, number>;
	
	    static createFrom(source: any = {}) {
	        return new RepoListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], store.RepositoryRecord);
	        this.counts = source["counts"];
	        this.relCounts = source["relCounts"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class RepoSyncResult {
	    repositories: number;
	    groups: number;
	    errors: number;
	
	    static createFrom(source: any = {}) {
	        return new RepoSyncResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repositories = source["repositories"];
	        this.groups = source["groups"];
	        this.errors = source["errors"];
	    }
	}
	export class RunCommandRequest {
	    commandId: string;
	    command: string;
	    cwd: string;
	    env: Record<string, string>;
	    variables: Record<string, string>;
	    confirmDangerous: boolean;
	    timeout: number;
	
	    static createFrom(source: any = {}) {
	        return new RunCommandRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.commandId = source["commandId"];
	        this.command = source["command"];
	        this.cwd = source["cwd"];
	        this.env = source["env"];
	        this.variables = source["variables"];
	        this.confirmDangerous = source["confirmDangerous"];
	        this.timeout = source["timeout"];
	    }
	}
	export class RunCommandResult {
	    runId: string;
	    command: string;
	    cwd: string;
	    dangerous: boolean;
	    requiresConfirm: boolean;
	    exitCode: number;
	    durationMs: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new RunCommandResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runId = source["runId"];
	        this.command = source["command"];
	        this.cwd = source["cwd"];
	        this.dangerous = source["dangerous"];
	        this.requiresConfirm = source["requiresConfirm"];
	        this.exitCode = source["exitCode"];
	        this.durationMs = source["durationMs"];
	        this.error = source["error"];
	    }
	}
	export class RunParamsView {
	    hasRun: boolean;
	    run: store.RunRecord;
	    params: yunxiao.RunParam[];
	    branch: string;
	    commit: string;
	
	    static createFrom(source: any = {}) {
	        return new RunParamsView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hasRun = source["hasRun"];
	        this.run = this.convertValues(source["run"], store.RunRecord);
	        this.params = this.convertValues(source["params"], yunxiao.RunParam);
	        this.branch = source["branch"];
	        this.commit = source["commit"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class StopRunItem {
	    pipelineId: number;
	    runId: number;
	
	    static createFrom(source: any = {}) {
	        return new StopRunItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.runId = source["runId"];
	    }
	}
	export class SyncResult {
	    pipelines: number;
	    groups: number;
	    syncedAt: number;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelines = source["pipelines"];
	        this.groups = source["groups"];
	        this.syncedAt = source["syncedAt"];
	        this.message = source["message"];
	    }
	}
	export class TerminalSession {
	    id: string;
	    shell: string;
	    cwd: string;
	
	    static createFrom(source: any = {}) {
	        return new TerminalSession(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.shell = source["shell"];
	        this.cwd = source["cwd"];
	    }
	}
	export class UpdateInfo {
	    currentVersion: string;
	    latestVersion: string;
	    releaseNotes: string;
	    htmlUrl: string;
	    assetName: string;
	    assetUrl: string;
	    assetSize: number;
	    hasUpdate: boolean;
	    isDev: boolean;
	    canSelfUpdate: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.releaseNotes = source["releaseNotes"];
	        this.htmlUrl = source["htmlUrl"];
	        this.assetName = source["assetName"];
	        this.assetUrl = source["assetUrl"];
	        this.assetSize = source["assetSize"];
	        this.hasUpdate = source["hasUpdate"];
	        this.isDev = source["isDev"];
	        this.canSelfUpdate = source["canSelfUpdate"];
	    }
	}

}

export namespace projectcheck {
	
	export class AIConfig {
	    provider: string;
	    baseUrl: string;
	    apiKey?: string;
	    apiKeyEnv: string;
	    model: string;
	    maxTokens: number;
	    temperature: number;
	    systemPrompt?: string;
	    userPromptTemplate?: string;
	
	    static createFrom(source: any = {}) {
	        return new AIConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.baseUrl = source["baseUrl"];
	        this.apiKey = source["apiKey"];
	        this.apiKeyEnv = source["apiKeyEnv"];
	        this.model = source["model"];
	        this.maxTokens = source["maxTokens"];
	        this.temperature = source["temperature"];
	        this.systemPrompt = source["systemPrompt"];
	        this.userPromptTemplate = source["userPromptTemplate"];
	    }
	}
	export class ReportConfig {
	    language: string;
	    filenamePattern: string;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new ReportConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.filenamePattern = source["filenamePattern"];
	        this.title = source["title"];
	    }
	}
	export class Project {
	    name: string;
	    repoPath: string;
	    outputDir: string;
	    branches: string;
	    excludeMerges: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Project(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.repoPath = source["repoPath"];
	        this.outputDir = source["outputDir"];
	        this.branches = source["branches"];
	        this.excludeMerges = source["excludeMerges"];
	    }
	}
	export class Schedule {
	    periodDays: number;
	    alignToMonday: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Schedule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.periodDays = source["periodDays"];
	        this.alignToMonday = source["alignToMonday"];
	    }
	}
	export class Config {
	    ai: AIConfig;
	    schedule: Schedule;
	    projects: Project[];
	    authorMap: Record<string, string>;
	    report: ReportConfig;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ai = this.convertValues(source["ai"], AIConfig);
	        this.schedule = this.convertValues(source["schedule"], Schedule);
	        this.projects = this.convertValues(source["projects"], Project);
	        this.authorMap = source["authorMap"];
	        this.report = this.convertValues(source["report"], ReportConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class ReportInfo {
	    name: string;
	    path: string;
	    size: number;
	    modTime: number;
	
	    static createFrom(source: any = {}) {
	        return new ReportInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.modTime = source["modTime"];
	    }
	}

}

export namespace runconfig {
	
	export class ParamDef {
	    key: string;
	    description: string;
	    value?: string;
	    defaultValue?: string;
	    encrypted?: boolean;
	    runningConfig: boolean;
	    type?: string;
	    optionType?: string;
	    metaData?: string;
	    options?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ParamDef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.description = source["description"];
	        this.value = source["value"];
	        this.defaultValue = source["defaultValue"];
	        this.encrypted = source["encrypted"];
	        this.runningConfig = source["runningConfig"];
	        this.type = source["type"];
	        this.optionType = source["optionType"];
	        this.metaData = source["metaData"];
	        this.options = source["options"];
	    }
	}
	export class RunInvocation {
	    envs?: Record<string, string>;
	    runningBranchs?: Record<string, string>;
	    runningTags?: Record<string, string>;
	    branchModeBranchs?: string[];
	    runningPipelineArtifacts?: Record<string, string>;
	    runningAcrArtifacts?: Record<string, string>;
	    runningPackagesArtifacts?: Record<string, string>;
	    comment?: string;
	
	    static createFrom(source: any = {}) {
	        return new RunInvocation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.envs = source["envs"];
	        this.runningBranchs = source["runningBranchs"];
	        this.runningTags = source["runningTags"];
	        this.branchModeBranchs = source["branchModeBranchs"];
	        this.runningPipelineArtifacts = source["runningPipelineArtifacts"];
	        this.runningAcrArtifacts = source["runningAcrArtifacts"];
	        this.runningPackagesArtifacts = source["runningPackagesArtifacts"];
	        this.comment = source["comment"];
	    }
	}

}

export namespace search {
	
	export class Range {
	    start: number;
	    end: number;
	
	    static createFrom(source: any = {}) {
	        return new Range(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = source["start"];
	        this.end = source["end"];
	    }
	}

}

export namespace store {
	
	export class AuditLog {
	    id: number;
	    time: number;
	    action: string;
	    target: string;
	    detail: string;
	    result: string;
	
	    static createFrom(source: any = {}) {
	        return new AuditLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = source["time"];
	        this.action = source["action"];
	        this.target = source["target"];
	        this.detail = source["detail"];
	        this.result = source["result"];
	    }
	}
	export class BatchItem {
	    batchId: string;
	    idx: number;
	    target: string;
	    label: string;
	    status: string;
	    message: string;
	    resultRunId: number;
	    runId: number;
	    startedAt: number;
	    finishedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new BatchItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batchId = source["batchId"];
	        this.idx = source["idx"];
	        this.target = source["target"];
	        this.label = source["label"];
	        this.status = source["status"];
	        this.message = source["message"];
	        this.resultRunId = source["resultRunId"];
	        this.runId = source["runId"];
	        this.startedAt = source["startedAt"];
	        this.finishedAt = source["finishedAt"];
	    }
	}
	export class BatchWithItems {
	    id: string;
	    orgId: string;
	    kind: string;
	    title: string;
	    paramsJson: string;
	    status: string;
	    createdAt: number;
	    finishedAt: number;
	    items: BatchItem[];
	
	    static createFrom(source: any = {}) {
	        return new BatchWithItems(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.orgId = source["orgId"];
	        this.kind = source["kind"];
	        this.title = source["title"];
	        this.paramsJson = source["paramsJson"];
	        this.status = source["status"];
	        this.createdAt = source["createdAt"];
	        this.finishedAt = source["finishedAt"];
	        this.items = this.convertValues(source["items"], BatchItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PipelineRecord {
	    pipelineId: number;
	    name: string;
	    creator: string;
	    createTime: number;
	    groupId: number;
	    groupName: string;
	    envId: number;
	    envName: string;
	    type: string;
	    tags: string[];
	    denied: boolean;
	    syncedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new PipelineRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.name = source["name"];
	        this.creator = source["creator"];
	        this.createTime = source["createTime"];
	        this.groupId = source["groupId"];
	        this.groupName = source["groupName"];
	        this.envId = source["envId"];
	        this.envName = source["envName"];
	        this.type = source["type"];
	        this.tags = source["tags"];
	        this.denied = source["denied"];
	        this.syncedAt = source["syncedAt"];
	    }
	}
	export class PipelineTagSummary {
	    tag: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new PipelineTagSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tag = source["tag"];
	        this.count = source["count"];
	    }
	}
	export class PipelineTagView {
	    tag: string;
	    source: string;
	    state: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new PipelineTagView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tag = source["tag"];
	        this.source = source["source"];
	        this.state = source["state"];
	        this.reason = source["reason"];
	    }
	}
	export class ReleaseRecord {
	    pipelineId: number;
	    runId: number;
	    version: string;
	    refType: string;
	    commitId: string;
	    repoUrl: string;
	    status: string;
	    triggerMode: number;
	    creator: string;
	    comment: string;
	    startedAt: number;
	    finishedAt: number;
	    fetchedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ReleaseRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.runId = source["runId"];
	        this.version = source["version"];
	        this.refType = source["refType"];
	        this.commitId = source["commitId"];
	        this.repoUrl = source["repoUrl"];
	        this.status = source["status"];
	        this.triggerMode = source["triggerMode"];
	        this.creator = source["creator"];
	        this.comment = source["comment"];
	        this.startedAt = source["startedAt"];
	        this.finishedAt = source["finishedAt"];
	        this.fetchedAt = source["fetchedAt"];
	    }
	}
	export class RepositoryRecord {
	    repoId: number;
	    name: string;
	    path: string;
	    httpUrl: string;
	    sshUrl: string;
	    webUrl: string;
	    defaultBranch: string;
	    visibility: string;
	    accessLevel: number;
	    archived: boolean;
	    lastActivityAt: number;
	    namespaceId: number;
	    localPath: string;
	    fav: boolean;
	    syncedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new RepositoryRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repoId = source["repoId"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.httpUrl = source["httpUrl"];
	        this.sshUrl = source["sshUrl"];
	        this.webUrl = source["webUrl"];
	        this.defaultBranch = source["defaultBranch"];
	        this.visibility = source["visibility"];
	        this.accessLevel = source["accessLevel"];
	        this.archived = source["archived"];
	        this.lastActivityAt = source["lastActivityAt"];
	        this.namespaceId = source["namespaceId"];
	        this.localPath = source["localPath"];
	        this.fav = source["fav"];
	        this.syncedAt = source["syncedAt"];
	    }
	}
	export class RunRecord {
	    pipelineId: number;
	    pipelineRunId: number;
	    status: string;
	    startTime: number;
	    endTime: number;
	    triggerMode: number;
	    creatorAccountId: string;
	    branch: string;
	    commitId: string;
	
	    static createFrom(source: any = {}) {
	        return new RunRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.pipelineRunId = source["pipelineRunId"];
	        this.status = source["status"];
	        this.startTime = source["startTime"];
	        this.endTime = source["endTime"];
	        this.triggerMode = source["triggerMode"];
	        this.creatorAccountId = source["creatorAccountId"];
	        this.branch = source["branch"];
	        this.commitId = source["commitId"];
	    }
	}

}

export namespace terminal {
	
	export class ShellInfo {
	    id: string;
	    name: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new ShellInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}

}

export namespace yunxiao {
	
	export class Organization {
	    id: string;
	    name: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new Organization(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	    }
	}
	export class Pipeline {
	    pipelineId: number;
	    pipelineName: string;
	    createAccountId: string;
	    createTime: number;
	
	    static createFrom(source: any = {}) {
	        return new Pipeline(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pipelineId = source["pipelineId"];
	        this.pipelineName = source["pipelineName"];
	        this.createAccountId = source["createAccountId"];
	        this.createTime = source["createTime"];
	    }
	}
	export class PipelinePage {
	    items: Pipeline[];
	    page: number;
	    perPage: number;
	    total: number;
	    totalPages: number;
	
	    static createFrom(source: any = {}) {
	        return new PipelinePage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], Pipeline);
	        this.page = source["page"];
	        this.perPage = source["perPage"];
	        this.total = source["total"];
	        this.totalPages = source["totalPages"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Ref {
	    name: string;
	    commit: string;
	
	    static createFrom(source: any = {}) {
	        return new Ref(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.commit = source["commit"];
	    }
	}
	export class RunParam {
	    key: string;
	    value: string;
	    defaultValue: string;
	    description: string;
	    encrypted: boolean;
	    masked: boolean;
	    runningConfig: boolean;
	    type: string;
	    optionType: string;
	    metaData: string;
	
	    static createFrom(source: any = {}) {
	        return new RunParam(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	        this.defaultValue = source["defaultValue"];
	        this.description = source["description"];
	        this.encrypted = source["encrypted"];
	        this.masked = source["masked"];
	        this.runningConfig = source["runningConfig"];
	        this.type = source["type"];
	        this.optionType = source["optionType"];
	        this.metaData = source["metaData"];
	    }
	}

}

