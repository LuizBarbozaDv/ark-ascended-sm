export namespace main {
	
	export class AppUpdate {
	    current: string;
	    latest: string;
	    available: boolean;
	    dev: boolean;
	    pageUrl: string;
	    notes: string;
	
	    static createFrom(source: any = {}) {
	        return new AppUpdate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.available = source["available"];
	        this.dev = source["dev"];
	        this.pageUrl = source["pageUrl"];
	        this.notes = source["notes"];
	    }
	}
	export class CFClass {
	    id: number;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new CFClass(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class CFMod {
	    id: number;
	    name: string;
	    summary: string;
	    url: string;
	    logo: string;
	    authors: string[];
	    downloads: number;
	    updated: string;
	    categories: string[];
	    classId: number;
	    available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CFMod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.summary = source["summary"];
	        this.url = source["url"];
	        this.logo = source["logo"];
	        this.authors = source["authors"];
	        this.downloads = source["downloads"];
	        this.updated = source["updated"];
	        this.categories = source["categories"];
	        this.classId = source["classId"];
	        this.available = source["available"];
	    }
	}
	export class CFPage {
	    mods: CFMod[];
	    index: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new CFPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mods = this.convertValues(source["mods"], CFMod);
	        this.index = source["index"];
	        this.total = source["total"];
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
	export class ClusterView {
	    id: string;
	    name: string;
	    key: string;
	    dir: string;
	    // Go type: time
	    createdAt: any;
	    members: string[];
	
	    static createFrom(source: any = {}) {
	        return new ClusterView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.key = source["key"];
	        this.dir = source["dir"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.members = source["members"];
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
	export class ConfigTab {
	    id: string;
	    label: string;
	    icon: string;
	    desc: string;
	    quickRate: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConfigTab(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.icon = source["icon"];
	        this.desc = source["desc"];
	        this.quickRate = source["quickRate"];
	    }
	}
	export class FoundServer {
	    dir: string;
	    folder: string;
	    installed: boolean;
	    serverId: string;
	    serverName: string;
	
	    static createFrom(source: any = {}) {
	        return new FoundServer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.folder = source["folder"];
	        this.installed = source["installed"];
	        this.serverId = source["serverId"];
	        this.serverName = source["serverName"];
	    }
	}
	export class IniDoc {
	    content: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new IniDoc(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.content = source["content"];
	        this.path = source["path"];
	    }
	}
	export class LogLine {
	    seq: number;
	    // Go type: time
	    time: any;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new LogLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.seq = source["seq"];
	        this.time = this.convertValues(source["time"], null);
	        this.text = source["text"];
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
	export class PanelConfig {
	    steamcmdPath: string;
	    language: string;
	    curseforgeKey: string;
	    theme: string;
	
	    static createFrom(source: any = {}) {
	        return new PanelConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steamcmdPath = source["steamcmdPath"];
	        this.language = source["language"];
	        this.curseforgeKey = source["curseforgeKey"];
	        this.theme = source["theme"];
	    }
	}
	export class Server {
	    id: string;
	    name: string;
	    game: string;
	    installDir: string;
	    map: string;
	    sessionName: string;
	    port: number;
	    queryPort: number;
	    rconPort: number;
	    maxPlayers: number;
	    serverPassword: string;
	    adminPassword: string;
	    mods: string;
	    clusterId: string;
	    extraArgs: string;
	    battlEye: boolean;
	    autoRestart: boolean;
	    hideConsole: boolean;
	    crossplay: boolean;
	    clusterDir: string;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Server(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.game = source["game"];
	        this.installDir = source["installDir"];
	        this.map = source["map"];
	        this.sessionName = source["sessionName"];
	        this.port = source["port"];
	        this.queryPort = source["queryPort"];
	        this.rconPort = source["rconPort"];
	        this.maxPlayers = source["maxPlayers"];
	        this.serverPassword = source["serverPassword"];
	        this.adminPassword = source["adminPassword"];
	        this.mods = source["mods"];
	        this.clusterId = source["clusterId"];
	        this.extraArgs = source["extraArgs"];
	        this.battlEye = source["battlEye"];
	        this.autoRestart = source["autoRestart"];
	        this.hideConsole = source["hideConsole"];
	        this.crossplay = source["crossplay"];
	        this.clusterDir = source["clusterDir"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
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
	export class Status {
	    state: string;
	    pid?: number;
	    // Go type: time
	    startedAt?: any;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.pid = source["pid"];
	        this.startedAt = this.convertValues(source["startedAt"], null);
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
	export class ServerView {
	    id: string;
	    name: string;
	    game: string;
	    installDir: string;
	    map: string;
	    sessionName: string;
	    port: number;
	    queryPort: number;
	    rconPort: number;
	    maxPlayers: number;
	    serverPassword: string;
	    adminPassword: string;
	    mods: string;
	    clusterId: string;
	    extraArgs: string;
	    battlEye: boolean;
	    autoRestart: boolean;
	    hideConsole: boolean;
	    crossplay: boolean;
	    clusterDir: string;
	    // Go type: time
	    createdAt: any;
	    status: Status;
	    command: string;
	    configDir: string;
	    installed: boolean;
	    warning?: string;
	    pending: number;
	    build: string;
	    latestBuild: string;
	    outdated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ServerView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.game = source["game"];
	        this.installDir = source["installDir"];
	        this.map = source["map"];
	        this.sessionName = source["sessionName"];
	        this.port = source["port"];
	        this.queryPort = source["queryPort"];
	        this.rconPort = source["rconPort"];
	        this.maxPlayers = source["maxPlayers"];
	        this.serverPassword = source["serverPassword"];
	        this.adminPassword = source["adminPassword"];
	        this.mods = source["mods"];
	        this.clusterId = source["clusterId"];
	        this.extraArgs = source["extraArgs"];
	        this.battlEye = source["battlEye"];
	        this.autoRestart = source["autoRestart"];
	        this.hideConsole = source["hideConsole"];
	        this.crossplay = source["crossplay"];
	        this.clusterDir = source["clusterDir"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.status = this.convertValues(source["status"], Status);
	        this.command = source["command"];
	        this.configDir = source["configDir"];
	        this.installed = source["installed"];
	        this.warning = source["warning"];
	        this.pending = source["pending"];
	        this.build = source["build"];
	        this.latestBuild = source["latestBuild"];
	        this.outdated = source["outdated"];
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
	export class Setting {
	    id: string;
	    file: string;
	    section: string;
	    key: string;
	    type: string;
	    default: string;
	    tab: string;
	    group: string;
	    label: string;
	    desc?: string;
	    min: number;
	    max: number;
	    step: number;
	    rate?: boolean;
	    inverse?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Setting(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.file = source["file"];
	        this.section = source["section"];
	        this.key = source["key"];
	        this.type = source["type"];
	        this.default = source["default"];
	        this.tab = source["tab"];
	        this.group = source["group"];
	        this.label = source["label"];
	        this.desc = source["desc"];
	        this.min = source["min"];
	        this.max = source["max"];
	        this.step = source["step"];
	        this.rate = source["rate"];
	        this.inverse = source["inverse"];
	    }
	}

}

