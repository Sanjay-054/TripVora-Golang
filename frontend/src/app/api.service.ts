import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';
@Injectable({providedIn:'root'})
export class ApiService {
 private http=inject(HttpClient); private csrf='';
 async init(){const r:any=await firstValueFrom(this.http.get('/api?action=csrf',{withCredentials:true}));this.csrf=r.csrf;}
 get(action:string,params:Record<string,string|number>={}){const q=new URLSearchParams({action,...Object.fromEntries(Object.entries(params).map(([k,v])=>[k,String(v)]))});return firstValueFrom(this.http.get<any>('/api?'+q.toString(),{withCredentials:true}));}
 post(action:string,data:any={}){return firstValueFrom(this.http.post<any>('/api?action='+encodeURIComponent(action),data,{withCredentials:true,headers:new HttpHeaders({'X-CSRF-Token':this.csrf})}));}
}
