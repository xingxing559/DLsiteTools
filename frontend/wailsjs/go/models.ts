export namespace models {
	
	export class DlsiteAnnounceSeason {
	    id: string;
	    label: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new DlsiteAnnounceSeason(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.count = source["count"];
	    }
	}
	export class DlsiteCalDay {
	    date: string;
	    day: number;
	    hasItems: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DlsiteCalDay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.day = source["day"];
	        this.hasItems = source["hasItems"];
	    }
	}
	export class DlsiteItem {
	    workNo: string;
	    name: string;
	    url: string;
	    image: string;
	    maker: string;
	    makerId: string;
	    price: string;
	    original: string;
	    discount: string;
	    rating: string;
	    dlCount: string;
	    release: string;
	    workType: string;
	    age: string;
	    rank: number;
	    onSale: boolean;
	    site: string;
	
	    static createFrom(source: any = {}) {
	        return new DlsiteItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workNo = source["workNo"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.image = source["image"];
	        this.maker = source["maker"];
	        this.makerId = source["makerId"];
	        this.price = source["price"];
	        this.original = source["original"];
	        this.discount = source["discount"];
	        this.rating = source["rating"];
	        this.dlCount = source["dlCount"];
	        this.release = source["release"];
	        this.workType = source["workType"];
	        this.age = source["age"];
	        this.rank = source["rank"];
	        this.onSale = source["onSale"];
	        this.site = source["site"];
	    }
	}
	export class DlsiteListQuery {
	    kind: string;
	    site: string;
	    term: string;
	    order: string;
	    page: number;
	    date: string;
	    category: string;
	    mode: string;
	    season: string;
	
	    static createFrom(source: any = {}) {
	        return new DlsiteListQuery(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.site = source["site"];
	        this.term = source["term"];
	        this.order = source["order"];
	        this.page = source["page"];
	        this.date = source["date"];
	        this.category = source["category"];
	        this.mode = source["mode"];
	        this.season = source["season"];
	    }
	}
	export class DlsiteListResult {
	    kind: string;
	    site: string;
	    term: string;
	    order: string;
	    page: number;
	    pages: number;
	    date: string;
	    category: string;
	    mode: string;
	    season: string;
	    month: string;
	    seasons: DlsiteAnnounceSeason[];
	    prevDate: string;
	    nextDate: string;
	    total: number;
	    days: DlsiteCalDay[];
	    items: DlsiteItem[];
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new DlsiteListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.site = source["site"];
	        this.term = source["term"];
	        this.order = source["order"];
	        this.page = source["page"];
	        this.pages = source["pages"];
	        this.date = source["date"];
	        this.category = source["category"];
	        this.mode = source["mode"];
	        this.season = source["season"];
	        this.month = source["month"];
	        this.seasons = this.convertValues(source["seasons"], DlsiteAnnounceSeason);
	        this.prevDate = source["prevDate"];
	        this.nextDate = source["nextDate"];
	        this.total = source["total"];
	        this.days = this.convertValues(source["days"], DlsiteCalDay);
	        this.items = this.convertValues(source["items"], DlsiteItem);
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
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
	export class DlsiteProductResult {
	    workNo: string;
	    name: string;
	    url: string;
	    image: string;
	    samples: string[];
	    maker: string;
	    makerId: string;
	    price: string;
	    original: string;
	    discount: string;
	    rating: string;
	    rateCount: string;
	    dlCount: string;
	    release: string;
	    workType: string;
	    age: string;
	    site: string;
	    intro: string;
	    genres: string[];
	    voiceBy: string[];
	    illustBy: string[];
	    scenarioBy: string[];
	    onSale: boolean;
	    cachedAt: string;
	    fromCache: boolean;
	    cacheExpired: boolean;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new DlsiteProductResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workNo = source["workNo"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.image = source["image"];
	        this.samples = source["samples"];
	        this.maker = source["maker"];
	        this.makerId = source["makerId"];
	        this.price = source["price"];
	        this.original = source["original"];
	        this.discount = source["discount"];
	        this.rating = source["rating"];
	        this.rateCount = source["rateCount"];
	        this.dlCount = source["dlCount"];
	        this.release = source["release"];
	        this.workType = source["workType"];
	        this.age = source["age"];
	        this.site = source["site"];
	        this.intro = source["intro"];
	        this.genres = source["genres"];
	        this.voiceBy = source["voiceBy"];
	        this.illustBy = source["illustBy"];
	        this.scenarioBy = source["scenarioBy"];
	        this.onSale = source["onSale"];
	        this.cachedAt = source["cachedAt"];
	        this.fromCache = source["fromCache"];
	        this.cacheExpired = source["cacheExpired"];
	        this.warning = source["warning"];
	    }
	}
	export class NetworkSettingsDTO {
	    enabled: boolean;
	    mode: string;
	    proxyUrl: string;
	    proxyLabel: string;
	    timeoutSec: number;
	
	    static createFrom(source: any = {}) {
	        return new NetworkSettingsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.mode = source["mode"];
	        this.proxyUrl = source["proxyUrl"];
	        this.proxyLabel = source["proxyLabel"];
	        this.timeoutSec = source["timeoutSec"];
	    }
	}
	export class ProxyTestResult {
	    ok: boolean;
	    proxy: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.proxy = source["proxy"];
	        this.message = source["message"];
	    }
	}
	export class UpdateInfo {
	    current: string;
	    latest: string;
	    available: boolean;
	    notes: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.available = source["available"];
	        this.notes = source["notes"];
	        this.url = source["url"];
	    }
	}

}

