"use client";

import { useState, useEffect } from "react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { api, DNSProvider, Certificate } from "@/lib/api";

export default function Home() {
  const [providers, setProviders] = useState<DNSProvider[]>([]);
  const [certs, setCerts] = useState<Certificate[]>([]);
  const [newProvider, setNewProvider] = useState({ name: "", type: "aliyun", config: "" });
  const [newCert, setNewCert] = useState({ domain: "", provider_id: 0, auto_renew: true });

  useEffect(() => {
    api.getProviders().then(setProviders).catch(() => {});
    api.getCerts().then(setCerts).catch(() => {});
  }, []);

  const handleAddProvider = async () => {
    await api.createProvider(newProvider);
    setProviders(await api.getProviders());
    setNewProvider({ name: "", type: "aliyun", config: "" });
  };

  const handleDeleteProvider = async (id: number) => {
    await api.deleteProvider(id);
    setProviders(await api.getProviders());
  };

  const handleIssueCert = async () => {
    await api.issueCert(newCert);
    setCerts(await api.getCerts());
    setNewCert({ domain: "", provider_id: 0, auto_renew: true });
  };

  const handleDeleteCert = async (id: number) => {
    await api.deleteCert(id);
    setCerts(await api.getCerts());
  };

  return (
    <div className="min-h-screen bg-background p-8">
      <h1 className="text-3xl font-bold mb-8">DNS & SSL 证书管理</h1>

      <Tabs defaultValue="providers" className="w-full">
        <TabsList>
          <TabsTrigger value="providers">DNS 服务商</TabsTrigger>
          <TabsTrigger value="certs">SSL 证书</TabsTrigger>
        </TabsList>

        <TabsContent value="providers">
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>DNS 服务商列表</CardTitle>
              <Dialog>
                <DialogTrigger asChild>
                  <Button>添加服务商</Button>
                </DialogTrigger>
                <DialogContent>
                  <DialogHeader>
                    <DialogTitle>添加 DNS 服务商</DialogTitle>
                  </DialogHeader>
                  <div className="space-y-4">
                    <div>
                      <Label>名称</Label>
                      <Input value={newProvider.name} onChange={(e) => setNewProvider({ ...newProvider, name: e.target.value })} />
                    </div>
                    <div>
                      <Label>类型</Label>
                      <Select value={newProvider.type} onValueChange={(v) => setNewProvider({ ...newProvider, type: v })}>
                        <SelectTrigger><SelectValue /></SelectTrigger>
                        <SelectContent>
                          <SelectItem value="aliyun">阿里云</SelectItem>
                          <SelectItem value="cloudflare">Cloudflare</SelectItem>
                          <SelectItem value="dnspod">DNSPod</SelectItem>
                        </SelectContent>
                      </Select>
                    </div>
                    <div>
                      <Label>配置 (JSON)</Label>
                      <Input value={newProvider.config} onChange={(e) => setNewProvider({ ...newProvider, config: e.target.value })} placeholder='{"access_key_id":"...","access_key_secret":"..."}' />
                    </div>
                    <Button onClick={handleAddProvider}>保存</Button>
                  </div>
                </DialogContent>
              </Dialog>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>ID</TableHead>
                    <TableHead>名称</TableHead>
                    <TableHead>类型</TableHead>
                    <TableHead>操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {providers.map((p) => (
                    <TableRow key={p.id}>
                      <TableCell>{p.id}</TableCell>
                      <TableCell>{p.name}</TableCell>
                      <TableCell>{p.type}</TableCell>
                      <TableCell>
                        <Button variant="destructive" size="sm" onClick={() => handleDeleteProvider(p.id)}>删除</Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="certs">
          <Card>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle>SSL 证书列表</CardTitle>
              <Dialog>
                <DialogTrigger asChild>
                  <Button>申请证书</Button>
                </DialogTrigger>
                <DialogContent>
                  <DialogHeader>
                    <DialogTitle>申请 SSL 证书</DialogTitle>
                  </DialogHeader>
                  <div className="space-y-4">
                    <div>
                      <Label>域名</Label>
                      <Input value={newCert.domain} onChange={(e) => setNewCert({ ...newCert, domain: e.target.value })} placeholder="example.com" />
                    </div>
                    <div>
                      <Label>DNS 服务商</Label>
                      <Select value={String(newCert.provider_id)} onValueChange={(v) => setNewCert({ ...newCert, provider_id: Number(v) })}>
                        <SelectTrigger><SelectValue placeholder="选择服务商" /></SelectTrigger>
                        <SelectContent>
                          {providers.map((p) => (
                            <SelectItem key={p.id} value={String(p.id)}>{p.name}</SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>
                    <Button onClick={handleIssueCert}>申请</Button>
                  </div>
                </DialogContent>
              </Dialog>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>域名</TableHead>
                    <TableHead>过期时间</TableHead>
                    <TableHead>自动续期</TableHead>
                    <TableHead>操作</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {certs.map((c) => (
                    <TableRow key={c.id}>
                      <TableCell>{c.domain}</TableCell>
                      <TableCell>{new Date(c.expire_at).toLocaleDateString()}</TableCell>
                      <TableCell>{c.auto_renew ? "是" : "否"}</TableCell>
                      <TableCell>
                        <Button variant="destructive" size="sm" onClick={() => handleDeleteCert(c.id)}>删除</Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  );
}
